package cmd

import (
	"os"
	"regexp"
	"slices"
	"sort"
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

// TestShellInitCommandListSync ensures the hardcoded command list in the
// shell-init script stays in sync with the registered Cobra commands.
func TestShellInitCommandListSync(t *testing.T) {
	// Extract the command list from the shell script string.
	// The pattern is: ! " cmd1 cmd2 ... " =~ " $cmd "
	r, w, _ := os.Pipe()
	oldStdout := os.Stdout
	os.Stdout = w
	runShellInit(nil, nil)
	w.Close()
	os.Stdout = oldStdout
	buf := make([]byte, 8192)
	n, _ := r.Read(buf)
	r.Close()
	script := string(buf[:n])

	re := regexp.MustCompile(`! " ([^"]+)" =~ " \$cmd "`)
	m := re.FindStringSubmatch(script)
	if m == nil {
		t.Fatal("could not find command list pattern in shell-init output")
	}
	shellCmds := strings.Fields(m[1])
	sort.Strings(shellCmds)

	// Build the expected list from registered Cobra commands (excluding "use",
	// which is handled separately in the shell function's "use" branch).
	var cobraCmds []string
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "use" {
			continue
		}
		cobraCmds = append(cobraCmds, cmd.Name())
		for _, alias := range cmd.Aliases {
			cobraCmds = append(cobraCmds, alias)
		}
	}
	// Add Cobra built-ins that appear in the shell list
	cobraCmds = append(cobraCmds, "help", "completion")
	sort.Strings(cobraCmds)

	for _, cmd := range cobraCmds {
		if !slices.Contains(shellCmds, cmd) {
			t.Errorf("command %q registered in Cobra but missing from shell-init command list", cmd)
		}
	}
	for _, cmd := range shellCmds {
		if !slices.Contains(cobraCmds, cmd) {
			t.Errorf("command %q in shell-init command list but not registered in Cobra", cmd)
		}
	}
}
