package pm

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type WingetManager struct{ tabIndex int }

func NewWingetManager(tabIndex int) *WingetManager { return &WingetManager{tabIndex: tabIndex} }
func (w *WingetManager) Name() string              { return "winget" }
func (w *WingetManager) TabLabel() string          { return "WinGet" }

// ListInstalled lists packages from the "winget list" table, whose columns carry
// the installed version, and validates the identifiers against "winget export",
// which reports exact PackageIdentifiers. Current winget clients write no
// Version field in the export document and omit registry-installed MSIX/ARP
// entries, so the export is used as an ID whitelist rather than as the source
// of truth.
func (w *WingetManager) ListInstalled() tea.Cmd {
	return func() tea.Msg {
		if _, err := exec.LookPath("winget"); err != nil {
			return PackageListMsg{TabIndex: w.tabIndex}
		}

		out, err := runOutput(listTimeout, "winget", "list", "--accept-source-agreements", "--disable-interactivity")
		if err != nil {
			return PackageListMsg{Err: err, TabIndex: w.tabIndex}
		}
		names, versions := parseWingetList(string(out))

		if exported, err := wingetExportIDs(); err == nil {
			names, versions = reconcileWinget(names, versions, exported)
		}

		return PackageListMsg{Packages: names, Versions: versions, TabIndex: w.tabIndex}
	}
}

func (w *WingetManager) RunAction(packageName string, action Action, programChan chan<- tea.Msg) tea.Cmd {
	var args []string
	if action == Remove {
		args = []string{"uninstall", "--id", packageName, "--exact", "--disable-interactivity"}
	} else if action == Install {
		args = []string{"install", "--id", packageName, "--exact", "--accept-package-agreements", "--accept-source-agreements", "--disable-interactivity"}
	} else {
		args = []string{"upgrade", "--id", packageName, "--exact", "--accept-package-agreements", "--accept-source-agreements", "--disable-interactivity"}
	}
	return RunStream(programChan, packageName, action, "winget", "winget", args...)
}

// wingetExportDoc mirrors the JSON written by "winget export".
type wingetExportDoc struct {
	Sources []struct {
		Packages []struct {
			PackageIdentifier string `json:"PackageIdentifier"`
			Version           string `json:"Version"`
		} `json:"Packages"`
	} `json:"Sources"`
}

// wingetExportIDs writes a temporary export file, parses it and removes it,
// returning PackageIdentifier -> Version (empty for current clients).
func wingetExportIDs() (map[string]string, error) {
	f, err := os.CreateTemp("", "devpkgs-winget-*.json")
	if err != nil {
		return nil, err
	}
	path := f.Name()
	f.Close()
	defer os.Remove(path)

	if _, err := runOutput(listTimeout, "winget", "export",
		"--output", path,
		"--accept-source-agreements",
		"--disable-interactivity",
	); err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseWingetExport(data)
}

// reconcileWinget drops table rows whose ID does not appear in the export and
// therefore came from a mis-parsed line. Registry-installed packages (MSIX\...,
// ARP\...) are never in an export and are kept when the table gave them a
// version.
func reconcileWinget(names []string, versions map[string]string, exported map[string]string) ([]string, map[string]string) {
	kept := make([]string, 0, len(names))
	keptVersions := make(map[string]string, len(names))

	for _, id := range names {
		exportedVersion, inExport := exported[id]
		if !inExport && !isRegistryPackageID(id) {
			continue
		}

		version := versions[id]
		if version == "" {
			version = exportedVersion
		}
		kept = append(kept, id)
		keptVersions[id] = version
	}
	return kept, keptVersions
}

// isRegistryPackageID reports whether winget generated this identifier for
// software installed outside a configured source.
func isRegistryPackageID(id string) bool {
	return strings.HasPrefix(id, `MSIX\`) ||
		strings.HasPrefix(id, `ARP\`) ||
		strings.Contains(id, `\`)
}

func parseWingetExport(data []byte) (map[string]string, error) {
	var doc wingetExportDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}

	versions := make(map[string]string)
	for _, source := range doc.Sources {
		for _, pkg := range source.Packages {
			id := strings.TrimSpace(pkg.PackageIdentifier)
			if id == "" {
				continue
			}
			if _, seen := versions[id]; !seen {
				versions[id] = strings.TrimSpace(pkg.Version)
			}
		}
	}

	if len(versions) == 0 {
		return nil, fmt.Errorf("winget export listed no packages")
	}
	return versions, nil
}

// columnStarts returns the byte offset where each column of a winget table
// header begins, treating a run of two or more spaces as a separator.
func columnStarts(header string) []int {
	starts := []int{0}
	i := 0
	for i < len(header) {
		if header[i] != ' ' {
			i++
			continue
		}
		j := i
		for j < len(header) && header[j] == ' ' {
			j++
		}
		if j-i >= 2 && j < len(header) {
			starts = append(starts, j)
		}
		i = j
	}
	return starts
}

// columnIndex finds which header column carries the given label, rather than
// trusting the first textual match in the line.
func columnIndex(header string, starts []int, label string) int {
	for idx, start := range starts {
		end := len(header)
		if idx+1 < len(starts) {
			end = starts[idx+1]
		}
		if start <= len(header) && end <= len(header) && strings.Contains(header[start:end], label) {
			return idx
		}
	}
	return -1
}

// wingetTableColumns locates the Id and Version columns of a winget table
// header. It reports false when the header does not carry both, which happens
// when the terminal is too narrow and winget omits columns.
func wingetTableColumns(header string) (idStart, idEnd, verStart, verEnd int, ok bool) {
	starts := columnStarts(header)
	idCol := columnIndex(header, starts, "Id")
	if idCol < 0 {
		idCol = columnIndex(header, starts, "ID")
	}
	verCol := columnIndex(header, starts, "Version")
	if idCol < 0 || verCol < 0 || idCol >= verCol {
		return 0, 0, 0, 0, false
	}

	idStart = starts[idCol]
	verStart = starts[verCol]
	idEnd = verStart
	verEnd = len(header)
	if verCol+1 < len(starts) {
		verEnd = starts[verCol+1]
	}
	return idStart, idEnd, verStart, verEnd, true
}

// parseWingetList is the legacy fallback: it derives column positions from the
// header line. Rows that are wrapped continuations, or whose Id column does not
// look like a WinGet identifier, are dropped rather than shown as phantom
// packages the user could act on.
func parseWingetList(output string) ([]string, map[string]string) {
	var names []string
	versions := make(map[string]string)
	lines := strings.Split(output, "\n")

	sepIdx := -1
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if len(trimmed) > 10 && strings.Count(trimmed, "-") > len(trimmed)/2 {
			sepIdx = i
			break
		}
	}
	if sepIdx < 1 {
		return nil, nil
	}

	idStart, idEnd, verStart, verEnd, ok := wingetTableColumns(lines[sepIdx-1])
	if !ok {
		return nil, nil
	}

	for _, raw := range lines[sepIdx+1:] {
		line := strings.TrimRight(raw, "\r\n")

		// Wrapped continuation lines do not reach the Version column and must
		// not become packages of their own.
		if len(line) <= verStart {
			continue
		}

		end := min(idEnd, len(line))
		if idStart >= end {
			continue
		}
		id := strings.TrimSpace(line[idStart:end])
		if id == "" || !looksLikeWingetID(id) {
			continue
		}

		version := ""
		vEnd := min(verEnd, len(line))
		if vEnd > verStart {
			version = strings.TrimSpace(line[verStart:vEnd])
			// Version is the first whitespace-delimited token of the column.
			if fields := strings.Fields(version); len(fields) > 0 {
				version = fields[0]
			}
		}

		if _, exists := versions[id]; !exists {
			names = append(names, id)
		}
		versions[id] = version
	}
	return names, versions
}

// looksLikeWingetID reports whether s resembles a real WinGet package
// identifier: dotted publisher.package names, or the ARP\/MSIX\/ names that
// winget generates for registry-installed software.
func looksLikeWingetID(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r == ' ' || r == '\t' {
			return false
		}
	}
	return strings.ContainsAny(s, ".\\")
}

type WingetDetailData struct {
	ID          string
	Version     string
	Publisher   string
	Homepage    string
	License     string
	Description string
}

type WingetDetailMsg struct {
	PackageID string
	Data      *WingetDetailData
	Err       error
}

func ParseWingetShow(id string, output string) *WingetDetailData {
	data := &WingetDetailData{ID: id}
	lines := strings.Split(output, "\n")
	inDesc := false
	var descLines []string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		if strings.HasPrefix(line, "Version:") {
			inDesc = false
			data.Version = strings.TrimSpace(strings.TrimPrefix(line, "Version:"))
		} else if strings.HasPrefix(line, "Publisher:") {
			inDesc = false
			data.Publisher = strings.TrimSpace(strings.TrimPrefix(line, "Publisher:"))
		} else if strings.HasPrefix(line, "Homepage:") {
			inDesc = false
			data.Homepage = strings.TrimSpace(strings.TrimPrefix(line, "Homepage:"))
		} else if strings.HasPrefix(line, "License:") {
			inDesc = false
			data.License = strings.TrimSpace(strings.TrimPrefix(line, "License:"))
		} else if strings.HasPrefix(line, "Description:") {
			inDesc = true
		} else if inDesc {
			if strings.HasPrefix(line, "  ") || strings.HasPrefix(line, "\t") {
				descLines = append(descLines, trimmed)
			} else {
				inDesc = false
			}
		}
	}
	data.Description = strings.Join(descLines, " ")
	return data
}

func FetchWingetDetails(id string) tea.Cmd {
	return func() tea.Msg {
		out, err := runOutput(listTimeout, "winget", "show", "--id", id, "--accept-source-agreements", "--disable-interactivity")
		if err != nil {
			return WingetDetailMsg{PackageID: id, Err: err}
		}
		return WingetDetailMsg{PackageID: id, Data: ParseWingetShow(id, string(out))}
	}
}
