package cmd

import (
	"os"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
)

func TestShellInitBashOutput(t *testing.T) {
	out := bashInit()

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
			t.Errorf("bash shell-init output missing %q", want)
		}
	}
}

func TestShellInitPowershellOutput(t *testing.T) {
	out := powershellInit()

	checks := []string{
		"function ccm",
		"ccm.exe",
		"post-session",
		"$isUse = $true",
		".ccm-session.lock",
		"$PID | Out-File",
		"$LASTEXITCODE",
	}
	for _, want := range checks {
		if !strings.Contains(out, want) {
			t.Errorf("powershell shell-init output missing %q", want)
		}
	}
}

func TestShellInitShellFlag(t *testing.T) {
	// Capture stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldStdout := os.Stdout
	os.Stdout = w

	shellFlag = "bash"
	if err := runShellInit(nil, nil); err != nil {
		os.Stdout = oldStdout
		t.Fatalf("runShellInit failed: %v", err)
	}
	shellFlag = "" // reset

	w.Close()
	os.Stdout = oldStdout

	buf := make([]byte, 8192)
	n, _ := r.Read(buf)
	out := string(buf[:n])
	r.Close()

	if !strings.Contains(out, "ccm()") {
		t.Error("--shell bash should output bash function")
	}
}

// TestShellInitCommandListSync ensures the hardcoded command list in the
// shell-init script stays in sync with the registered Cobra commands.
func TestShellInitCommandListSync(t *testing.T) {
	script := bashInit()

	re := regexp.MustCompile(`! " ([^"]+)" =~ " \$cmd "`)
	m := re.FindStringSubmatch(script)
	if m == nil {
		t.Fatal("could not find command list pattern in bash shell-init output")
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

// TestPowershellCommandListSync ensures the PowerShell command list stays
// in sync with the registered Cobra commands.
func TestPowershellCommandListSync(t *testing.T) {
	script := powershellInit()

	// Extract the builtins array from: $builtins = @("cmd1","cmd2",...)
	// It may span multiple lines, so collect everything between @( and )
	start := strings.Index(script, "$builtins = @(")
	if start == -1 {
		t.Fatal("could not find $builtins array in powershell shell-init output")
	}
	end := strings.Index(script[start:], ")")
	if end == -1 {
		t.Fatal("could not find closing ) for $builtins array")
	}
	block := script[start : start+end+1]

	re := regexp.MustCompile(`"([^"]+)"`)
	matches := re.FindAllStringSubmatch(block, -1)
	var psCmds []string
	for _, m := range matches {
		psCmds = append(psCmds, m[1])
	}
	sort.Strings(psCmds)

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
	cobraCmds = append(cobraCmds, "help", "completion")
	sort.Strings(cobraCmds)

	for _, cmd := range cobraCmds {
		if !slices.Contains(psCmds, cmd) {
			t.Errorf("command %q registered in Cobra but missing from powershell command list", cmd)
		}
	}
	for _, cmd := range psCmds {
		if !slices.Contains(cobraCmds, cmd) {
			t.Errorf("command %q in powershell command list but not registered in Cobra", cmd)
		}
	}
}
