package pm

import (
	"strings"
	"testing"
)

func TestParseWingetList(t *testing.T) {
	output := `Name                           Id                                       Version          Available        Source
----------------------------------------------------------------------------------------------------------------
Git                            Git.Git                                  2.54.0           2.55.0           winget
ShortPkg                       Short.Id                                 1.0.0`
	names, versions := parseWingetList(output)
	if len(names) != 2 {
		t.Fatalf("expected 2 packages, got %d: %v", len(names), names)
	}
	if versions["Git.Git"] != "2.54.0" {
		t.Errorf("Git.Git version = %q, want '2.54.0'", versions["Git.Git"])
	}
	if versions["Short.Id"] != "1.0.0" {
		t.Errorf("Short.Id version = %q, want '1.0.0'", versions["Short.Id"])
	}
}

func TestParseWingetShow(t *testing.T) {
	output := `Found Git [Git.Git]
Version: 2.55.0.3
Publisher: The Git Development Community
Description:
  Git is a free and open source distributed version control system.
  It is fast.
Homepage: https://gitforwindows.org/
License: GPL-2.0`
	data := ParseWingetShow("Git.Git", output)
	if data.Version != "2.55.0.3" || data.Publisher != "The Git Development Community" || data.Homepage != "https://gitforwindows.org/" || data.License != "GPL-2.0" || !strings.Contains(data.Description, "fast") {
		t.Fatalf("unexpected winget show parse: %+v", data)
	}
}

func TestParseWingetExport(t *testing.T) {
	// Real "winget export" output carries no Version field; the parser must
	// accept identifiers on their own.
	fixture := `{
  "$schema": "https://aka.ms/winget-packages.schema.2.0.json",
  "CreationDate": "2026-12-01T00:00:00.000-00:00",
  "Sources": [
    {
      "Packages": [
        { "PackageIdentifier": "Microsoft.VisualStudioCode" },
        { "PackageIdentifier": "Git.Git" },
        { "PackageIdentifier": "Git.Git" },
        { "PackageIdentifier": "  " }
      ],
      "SourceDetails": {
        "Identifier": "Microsoft.Winget.Source_examplepublisher",
        "Name": "winget",
        "Type": "Microsoft.PreIndexed.Package"
      }
    }
  ],
  "WinGetVersion": "1.10.340"
}`
	exported, err := parseWingetExport([]byte(fixture))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(exported) != 2 {
		t.Fatalf("expected 2 unique identifiers, got %d: %v", len(exported), exported)
	}
	if _, ok := exported["Git.Git"]; !ok {
		t.Error("Git.Git missing from export set")
	}
	if v := exported["Git.Git"]; v != "" {
		t.Errorf("export version should be empty for current clients, got %q", v)
	}
}

func TestParseWingetExportEmpty(t *testing.T) {
	if _, err := parseWingetExport([]byte(`{"Sources":[]}`)); err == nil {
		t.Fatal("expected an error when the export lists no packages")
	}
	if _, err := parseWingetExport([]byte(`not json`)); err == nil {
		t.Fatal("expected an error for malformed json")
	}
}

func TestReconcileWinget(t *testing.T) {
	names := []string{"Git.Git", "Microsoft.VisualStudio", `MSIX\ABCDEF123456.WhatsApp_x64`, "Code"}
	versions := map[string]string{
		"Git.Git":                    "2.54.0",
		"Microsoft.VisualStudio":     "17.11.0",
		`MSIX\ABCDEF123456.WhatsApp_x64`: "2.2625.101.0",
		"Code":                       "",
	}
	exported := map[string]string{"Git.Git": "", "Microsoft.VisualStudioCode": ""}

	kept, keptVersions := reconcileWinget(names, versions, exported)

	// Git.Git is in the export; Microsoft.VisualStudio and "Code" are mangled
	// rows absent from the export; the MSIX identifier is registry-installed.
	want := map[string]bool{"Git.Git": true, `MSIX\ABCDEF123456.WhatsApp_x64`: true}
	if len(kept) != len(want) {
		t.Fatalf("kept = %v, want %d entries", kept, len(want))
	}
	for _, id := range kept {
		if !want[id] {
			t.Errorf("unexpected id kept: %q", id)
		}
	}
	if keptVersions["Git.Git"] != "2.54.0" {
		t.Errorf("table version lost: %q", keptVersions["Git.Git"])
	}
}

func TestParseWingetListDropsWrappedAndPhantomRows(t *testing.T) {
	output := `Name                            Id                             Version      Available    Source
----------------------------------------------------------------------------------------------------
Microsoft Visual Studio Code    Microsoft.VisualStudioCode     1.95.3       1.96.0       winget
                                                 1.96.0
random junk line
Git                             Git.Git                        2.54.0                    winget`
	names, versions := parseWingetList(output)

	if len(names) != 2 {
		t.Fatalf("wrapped/phantom rows leaked into the list: %v", names)
	}
	if versions["Microsoft.VisualStudioCode"] != "1.95.3" {
		t.Errorf("version = %q, want 1.95.3", versions["Microsoft.VisualStudioCode"])
	}
	if versions["Git.Git"] != "2.54.0" {
		t.Errorf("version = %q, want 2.54.0", versions["Git.Git"])
	}
}

func TestLooksLikeWingetID(t *testing.T) {
	valid := []string{"Git.Git", `MSIX\Example.Messenger_x64`, `ARP\Machine\X64\Example`, "Python.Python.3.12"}
	invalid := []string{"", "just-a-name", "two words", "1757"}
	for _, id := range valid {
		if !looksLikeWingetID(id) {
			t.Errorf("%q should be accepted", id)
		}
	}
	for _, id := range invalid {
		if looksLikeWingetID(id) {
			t.Errorf("%q should be rejected", id)
		}
	}
}
