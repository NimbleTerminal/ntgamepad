// Copyright (c) 2026 Neomantra Corp.

//go:build !tinygo && !js && !wasip1

package ntgamepad

import (
	"bufio"
	"go/build/constraint"
	"os"
	"slices"
	"strings"
	"testing"
)

// Exactly one platform transport file matches each supported or fallback
// target, including TinyGo's wasip2 and wasm-unknown targets (which set
// GOOS=linux alongside WASI/WASM build tags).
func TestPlatformBuildTagsPartitionTargets(t *testing.T) {
	files := []struct {
		name string
		goos string // implicit filename GOOS constraint, if any
	}{
		{"gamepad_js.go", "js"},
		{"gamepad_darwin.go", "darwin"},
		{"gamepad_linux.go", "linux"},
		{"gamepad_other.go", ""},
	}
	exprs := make([]constraint.Expr, len(files))
	for i, f := range files {
		expr, ok := readBuildConstraint(t, f.name)
		if !ok {
			t.Skipf("%s not present in working directory", f.name)
		}
		exprs[i] = expr
	}

	targets := []struct {
		name string
		goos string
		tags []string
		want string
	}{
		{"go-darwin-arm64", "darwin", []string{"darwin", "arm64"}, "gamepad_darwin.go"},
		{"tinygo-darwin-arm64", "darwin", []string{"darwin", "arm64", "tinygo"}, "gamepad_other.go"},
		{"go-linux-amd64", "linux", []string{"linux", "amd64"}, "gamepad_linux.go"},
		{"tinygo-linux-amd64", "linux", []string{"linux", "amd64", "tinygo"}, "gamepad_linux.go"},
		{"go-windows-amd64", "windows", []string{"windows", "amd64"}, "gamepad_other.go"},
		{"tinygo-windows-amd64", "windows", []string{"windows", "amd64", "tinygo"}, "gamepad_other.go"},
		{"go-js-wasm", "js", []string{"js", "wasm"}, "gamepad_js.go"},
		{"tinygo-wasm", "js", []string{"js", "wasm", "tinygo", "tinygo.wasm"}, "gamepad_js.go"},
		{"go-wasip1", "wasip1", []string{"wasip1", "wasm"}, "gamepad_other.go"},
		{"tinygo-wasip1", "wasip1", []string{"wasip1", "wasm", "tinygo", "tinygo.wasm", "tinygo.wasi"}, "gamepad_other.go"},
		{"tinygo-wasip2", "linux", []string{"linux", "arm", "tinygo", "tinygo.wasm", "tinygo.wasi", "wasip2"}, "gamepad_other.go"},
		{"tinygo-wasm-unknown", "linux", []string{"linux", "arm", "tinygo", "tinygo.wasm", "wasm_unknown"}, "gamepad_other.go"},
	}

	for _, tc := range targets {
		var matched []string
		for i, f := range files {
			if f.goos != "" && f.goos != tc.goos {
				continue
			}
			if exprs[i].Eval(func(tag string) bool { return slices.Contains(tc.tags, tag) }) {
				matched = append(matched, f.name)
			}
		}
		if len(matched) != 1 || matched[0] != tc.want {
			t.Errorf("%s: matched %v, want [%s]", tc.name, matched, tc.want)
		}
	}
}

func readBuildConstraint(t *testing.T, path string) (constraint.Expr, bool) {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false
		}
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if constraint.IsGoBuild(line) {
			expr, err := constraint.Parse(line)
			if err != nil {
				t.Fatalf("%s: parse %q: %v", path, line, err)
			}
			return expr, true
		}
		if strings.HasPrefix(line, "package ") {
			break
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	t.Fatalf("%s: missing //go:build directive", path)
	return nil, false
}
