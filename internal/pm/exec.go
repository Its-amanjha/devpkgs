package pm

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"
)

const (
	// listTimeout bounds package-listing and metadata calls. A stalled network
	// source or a hung child must not freeze a tab forever.
	listTimeout = 60 * time.Second

	// actionTimeout bounds one upgrade/remove/install stream. Generous, because
	// a real install can compile from source.
	actionTimeout = 30 * time.Minute
)

// runOutput runs name with args under a timeout and returns its stdout.
//
// The child's stdin is deliberately left nil, which Go maps to the null device:
// package managers never inherit the TUI's terminal, so a hidden prompt reads
// EOF instead of swallowing the user's keystrokes.
func runOutput(timeout time.Duration, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	c := exec.CommandContext(ctx, name, args...)
	c.Stdin = nil

	out, err := c.Output()
	return out, timeoutErr(ctx, err, name, timeout)
}

// runCombinedOutput is runOutput for commands whose useful output (including
// errors) arrives on stderr, such as "winget search".
func runCombinedOutput(timeout time.Duration, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	c := exec.CommandContext(ctx, name, args...)
	c.Stdin = nil

	out, err := c.CombinedOutput()
	return out, timeoutErr(ctx, err, name, timeout)
}

// timeoutErr replaces the opaque "context deadline exceeded" with something the
// footer can show meaningfully.
func timeoutErr(ctx context.Context, err error, name string, timeout time.Duration) error {
	if err != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("%s timed out after %s", name, timeout)
	}
	return err
}
