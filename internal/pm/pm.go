package pm

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type Manager interface {
	Name() string
	TabLabel() string
	ListInstalled() tea.Cmd
	RunAction(packageName string, action Action, programChan chan<- tea.Msg) tea.Cmd
}

type Action string

const (
	Upgrade Action = "upgrade"
	Remove  Action = "remove"
	Install Action = "install"
)

type PackageListMsg struct {
	Packages []string
	Versions map[string]string
	Err      error
	TabIndex int
}

type ActionMsg struct {
	PackageName string
	Action      Action
	Manager     string
	Err         error
}

type LogLineMsg struct {
	Line string
}

type LogFinishMsg struct {
	Manager string
	Err     error
}

func RunStream(
	programChan chan<- tea.Msg,
	packageName string,
	action Action,
	manager string,
	cmdName string,
	args ...string,
) tea.Cmd {
	return func() tea.Msg {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), actionTimeout)
			defer cancel()

			c := exec.CommandContext(ctx, cmdName, args...)
			// Null device, never the TUI's terminal: a package manager that tries
			// to prompt reads EOF instead of eating the user's keystrokes.
			c.Stdin = nil
			stdout, err := c.StdoutPipe()
			if err != nil {
				programChan <- LogFinishMsg{Manager: manager, Err: err}
				programChan <- ActionMsg{PackageName: packageName, Action: action, Manager: manager, Err: err}
				return
			}
			c.Stderr = c.Stdout
			if err := c.Start(); err != nil {
				programChan <- LogFinishMsg{Manager: manager, Err: err}
				programChan <- ActionMsg{PackageName: packageName, Action: action, Manager: manager, Err: err}
				return
			}

			reader := bufio.NewReader(stdout)
			for {
				line, err := reader.ReadString('\n')
				if len(line) > 0 {
					trimmed := strings.TrimRight(line, "\r\n")
					programChan <- LogLineMsg{Line: trimmed}
				}
				if err != nil {
					break
				}
			}

			err = c.Wait()
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				err = fmt.Errorf("%s %s timed out after %s", cmdName, action, actionTimeout)
			}

			programChan <- LogFinishMsg{Manager: manager, Err: err}
			programChan <- ActionMsg{PackageName: packageName, Action: action, Manager: manager, Err: err}
		}()
		return nil
	}
}
