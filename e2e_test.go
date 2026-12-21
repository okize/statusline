package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// These tests run the built binary as Claude Code does, so they cover main's
// wiring: stdin, arguments, COLUMNS, and the exact bytes printed. What the
// lines say is tested in internal/statusline.

var binPath string

func TestMain(m *testing.M) {
	_ = os.Setenv("GIT_CONFIG_GLOBAL", os.DevNull) // fixtures ignore the machine's git config
	_ = os.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir, err := os.MkdirTemp("", "statusline-e2e")
	if err != nil {
		fmt.Fprintln(os.Stderr, "e2e: mktemp:", err)
		os.Exit(1)
	}
	binPath = filepath.Join(dir, "statusline")
	out, err := exec.Command("go", "build", "-o", binPath, ".").CombinedOutput()
	code := 1
	if err != nil {
		fmt.Fprintf(os.Stderr, "e2e: go build: %v\n%s", err, out)
	} else {
		code = m.Run()
	}
	_ = os.RemoveAll(dir) // os.Exit skips deferred calls
	os.Exit(code)
}

// runBin runs the binary; an empty columns leaves COLUMNS unset.
func runBin(t *testing.T, stdin, columns string, args ...string) string {
	t.Helper()
	cmd := exec.Command(binPath, args...)
	cmd.Stdin = strings.NewReader(stdin)
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "COLUMNS=") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	if columns != "" {
		cmd.Env = append(cmd.Env, "COLUMNS="+columns)
	}
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("running binary %v: %v", args, err)
	}
	return string(out)
}

func payload(dir string) string {
	return fmt.Sprintf(`{"model": {"display_name": "Opus"}, "workspace": {"current_dir": %q}}`, dir)
}

// A leading blank line, three lines, and exactly one trailing newline.
func TestE2EOutputShape(t *testing.T) {
	out := runBin(t, payload("/nonexistent"), "")
	l := strings.Split(out, "\n")
	if len(l) != 5 || l[0] != "" || l[4] != "" || l[1] == "" || l[2] == "" || l[3] == "" {
		t.Errorf("want a blank line, three lines and one trailing newline, got %q", out)
	}
}

func TestE2EColumns(t *testing.T) {
	long := "/nonexistent/a-quite-long-directory-name-for-truncation"
	for columns, truncated := range map[string]bool{"": false, "60": true, "wide": false, "-80": false} {
		out := runBin(t, payload(long), columns)
		if strings.Contains(out, long) == truncated {
			t.Errorf("COLUMNS=%q: want truncated=%v, got %q", columns, truncated, out)
		}
	}
}

func TestE2EGitSubcommand(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "repo")
	for _, args := range [][]string{{"init", "-q", "-b", "main", repo},
		{"-C", repo, "-c", "user.name=test", "-c", "user.email=test@test", "commit", "-q", "--allow-empty", "-m", "base"}} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}

	out := runBin(t, "", "", "git", repo)
	if l := strings.Split(out, "\n"); len(l) != 3 || !strings.Contains(l[0], "main") || l[2] != "" {
		t.Errorf("want the repo's two git lines, each ending in a newline, got %q", out)
	}
	if out := runBin(t, "", "", "git"); out != "not a git repo\n\n" {
		t.Errorf("with no directory: got %q", out)
	}
}

// A malformed payload prints nothing rather than a broken status line.
func TestE2EMalformedStdin(t *testing.T) {
	for _, stdin := range []string{`{"model":`, ""} {
		if out := runBin(t, stdin, ""); out != "" {
			t.Errorf("stdin %q: want no output, got %q", stdin, out)
		}
	}
}
