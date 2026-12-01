package pm

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"
)

// slowCommand returns a cross-platform command that takes roughly a second.
func slowCommand() (string, []string) {
	if runtime.GOOS == "windows" {
		return "cmd", []string{"/c", "ping -n 3 127.0.0.1"}
	}
	return "sleep", []string{"3"}
}

func TestRunOutputEnforcesTimeout(t *testing.T) {
	name, args := slowCommand()
	start := time.Now()
	_, err := runOutput(200*time.Millisecond, name, args...)
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("expected a timeout error, got nil")
	}
	if !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("error should mention the timeout, got: %v", err)
	}
	if elapsed > 5*time.Second {
		t.Fatalf("timeout was not enforced, call blocked for %s", elapsed)
	}
}

func TestTimeoutErr(t *testing.T) {
	// A genuine failure passes through untouched.
	boom := fmt.Errorf("exit status 1")
	if got := timeoutErr(context.Background(), boom, "brew", time.Second); !errors.Is(got, boom) {
		t.Fatalf("non-timeout error was rewritten: %v", got)
	}

	// A cancelled (not expired) context is not reported as a timeout.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got := timeoutErr(ctx, boom, "brew", time.Second); !strings.Contains(got.Error(), "exit status 1") {
		t.Fatalf("cancelled context misreported: %v", got)
	}

	// nil error stays nil.
	if got := timeoutErr(context.Background(), nil, "brew", time.Second); got != nil {
		t.Fatalf("nil error became %v", got)
	}
}

func TestRunOutputMissingCommand(t *testing.T) {
	if _, err := runOutput(time.Second, "devpkgs-definitely-not-a-command"); err == nil {
		t.Fatal("expected an error for a missing binary")
	}
}
