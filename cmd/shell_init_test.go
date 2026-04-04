package cmd

import (
	"os"
	"strings"
	"testing"
)

func TestShellInitOutput(t *testing.T) {
	// Capture stdout since runShellInit uses fmt.Print
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldStdout := os.Stdout
	os.Stdout = w

	if err := runShellInit(nil, nil); err != nil {
		os.Stdout = oldStdout
		t.Fatalf("runShellInit failed: %v", err)
	}

	w.Close()
	os.Stdout = oldStdout

	buf := make([]byte, 4096)
	n, _ := r.Read(buf)
	out := string(buf[:n])
	r.Close()

	checks := []string{
		"ccm()",
		`command ccm "$@"`,
		"post-session",
		"is_use=true",
		"profile p config status st s usage link unlink sync",
		".ccm-session.lock",
		`echo "$$"`,
	}
	for _, want := range checks {
		if !strings.Contains(out, want) {
			t.Errorf("shell-init output missing %q", want)
		}
	}
}
