// Copyright (c) 2026 Neomantra Corp.

//go:build !tinygo && !js && !wasip1

package ntgamepad

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Taskfile.yml's TINYGO_CHECK shell script enforces TINYGO_MIN and agrees with
// tinygoReleaseAtLeast on every valid, old, dev, and malformed version string.
func TestTaskfileTinyGoCheckMatches(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX sh stub test runs on Unix")
	}
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh not found")
	}
	minVal, script, ok := readTaskfileTinyGoCheck(t, "Taskfile.yml")
	if !ok {
		t.Skip("Taskfile.yml not present in working directory")
	}
	if minVal != tinygoMin {
		t.Fatalf("Taskfile.yml TINYGO_MIN = %q, want %q", minVal, tinygoMin)
	}
	rendered := strings.ReplaceAll(script, "{{.TINYGO_MIN}}", minVal)

	binDir := t.TempDir()
	fakeTinyGo := filepath.Join(binDir, "tinygo")
	stub := "#!/bin/sh\nprintf '%s\\n' \"$FAKE_TINYGO_OUT\"\n"
	if err := os.WriteFile(fakeTinyGo, []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	envPath := "PATH=" + binDir + string(os.PathListSeparator) + os.Getenv("PATH")

	for _, tc := range tinygoVersionCases {
		outLine := ""
		if tc.version != "" {
			outLine = "tinygo version " + tc.version + " linux/amd64 (using go version go1.26.8)"
		}
		cmd := exec.Command(sh, "-c", rendered)
		cmd.Env = append(os.Environ(), envPath, "FAKE_TINYGO_OUT="+outLine)
		out, runErr := cmd.CombinedOutput()
		got := runErr == nil
		if got != tc.want {
			t.Errorf("Taskfile TINYGO_CHECK on %q: ok=%v, want %v (output: %s)", tc.version, got, tc.want, strings.TrimSpace(string(out)))
		}
	}
}

func readTaskfileTinyGoCheck(t *testing.T, path string) (minVal, script string, ok bool) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", "", false
		}
		t.Fatal(err)
	}
	defer f.Close()

	var lines []string
	inBlock := false
	blockIndent := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		raw := sc.Text()
		trimmed := strings.TrimSpace(raw)
		if !inBlock {
			if after, found := strings.CutPrefix(trimmed, "TINYGO_MIN:"); found {
				minVal = strings.Trim(strings.TrimSpace(after), `'"`)
				continue
			}
			if trimmed == "TINYGO_CHECK: |" {
				inBlock = true
				continue
			}
			continue
		}
		if trimmed == "" {
			lines = append(lines, "")
			continue
		}
		indent := len(raw) - len(strings.TrimLeft(raw, " "))
		if blockIndent == 0 {
			blockIndent = indent
		}
		if indent < blockIndent {
			break
		}
		lines = append(lines, raw[blockIndent:])
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if minVal == "" || len(lines) == 0 {
		t.Fatalf("%s: did not find TINYGO_MIN and TINYGO_CHECK", path)
	}
	return minVal, strings.Join(lines, "\n"), true
}
