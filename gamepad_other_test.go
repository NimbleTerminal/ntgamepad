// Copyright (c) 2026 Neomantra Corp.

//go:build !js && (!darwin || tinygo) && (!linux || wasip1 || wasip2 || tinygo.wasi || tinygo.wasm)

package ntgamepad

import (
	"slices"
	"testing"
)

// Every unsupported target—Windows, WASI (including TinyGo wasip2, which sets
// GOOS=linux), and macOS under TinyGo—uses noopReader and reports
// NoteUnsupportedPlatform rather than probing host devices.
func TestUnsupportedPlatformReportsNote(t *testing.T) {
	want := []NoteCode{NoteUnsupportedPlatform}
	if got := codesOf(Notes()); !slices.Equal(got, want) {
		t.Fatalf("Notes() before Open = %v, want %v", got, want)
	}
	r := Open()
	if s := r.Poll(); s.Connected || s != (State{}) {
		t.Fatalf("Poll() = %+v, want zero State", s)
	}
	if pads := r.PollAll(make([]State, 0, MaxPads)); len(pads) != 0 {
		t.Fatalf("PollAll() = %+v, want none", pads)
	}
	if got := codesOf(Notes()); !slices.Equal(got, want) {
		t.Fatalf("Notes() after Poll = %v, want %v", got, want)
	}
	if err := r.Close(); err != nil {
		t.Fatalf("Close() = %v", err)
	}
	if got := codesOf(Notes()); !slices.Equal(got, want) {
		t.Fatalf("Notes() after Close = %v, want %v", got, want)
	}
}
