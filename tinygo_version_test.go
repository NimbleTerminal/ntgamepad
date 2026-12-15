// Copyright (c) 2026 Neomantra Corp.

package ntgamepad

import (
	"strconv"
	"strings"
	"testing"
)

// tinygoMin is the oldest TinyGo release ntgamepad supports (Taskfile.yml's TINYGO_MIN).
const tinygoMin = "0.45.0"

// tinygoVersionCases are shared by TestTinyGoReleaseAtLeast and
// TestTaskfileTinyGoCheckMatches so the Go helper and Taskfile.yml's shell
// check are exercised against the same inputs.
var tinygoVersionCases = []struct {
	version string
	want    bool
}{
	{"0.45.0", true},
	{"0.45.1", true},
	{"0.46.0", true},
	{"0.100.0", true},
	{"1.0.0", true},
	{"0.44.1", false},
	{"0.9.0", false},
	{"0.46", false},
	{"0.45", false},
	{"0", false},
	{"0.45.0.1", false},
	{"0..45", false},
	{".45.0", false},
	{"0.45.", false},
	{"0.46.0-dev-1b42440", false},
	{"0.46.0-dev", false},
	{"+0.45.0", false},
	{"", false},
}

// tinygoReleaseAtLeast reports whether version is a three-part release number
// (not a development or pre-release build) no older than minVersion.
func tinygoReleaseAtLeast(version, minVersion string) bool {
	parse := func(s string) ([3]int, bool) {
		var v [3]int
		parts := strings.Split(s, ".")
		if len(parts) != 3 {
			return v, false
		}
		for i, p := range parts {
			n, err := strconv.Atoi(p)
			if err != nil || n < 0 || strings.HasPrefix(p, "+") {
				return v, false
			}
			v[i] = n
		}
		return v, true
	}
	v, ok := parse(version)
	m, okMin := parse(minVersion)
	if !ok || !okMin {
		return false
	}
	for i := range v {
		if v[i] != m[i] {
			return v[i] > m[i]
		}
	}
	return true
}

// A TinyGo release of 0.45.0 or newer is accepted; an older release, a
// development build, or anything that is not three numbers is rejected.
func TestTinyGoReleaseAtLeast(t *testing.T) {
	for _, tc := range tinygoVersionCases {
		if got := tinygoReleaseAtLeast(tc.version, tinygoMin); got != tc.want {
			t.Errorf("tinygoReleaseAtLeast(%q, %q) = %v, want %v", tc.version, tinygoMin, got, tc.want)
		}
	}
}
