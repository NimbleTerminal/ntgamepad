// Copyright (c) 2026 Neomantra Corp.

package main

import (
	"image"
	"testing"

	tea "charm.land/bubbletea/v2"
)

var (
	benchPadImage *image.RGBA
	benchPadText  string
	benchPadView  string
)

// BenchmarkDrawPad times rendering a connected controller with held buttons
// and deflected sticks into a 720x400 RGBA frame.
func BenchmarkDrawPad(b *testing.B) {
	_ = drawPad(sample) // populate cached basePad outline once
	var img *image.RGBA
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		img = drawPad(sample)
	}
	benchPadImage = img
}

// BenchmarkTextPad times rendering a connected controller into the 62x13
// styled terminal cell grid.
func BenchmarkTextPad(b *testing.B) {
	var out string
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		out = textPad(sample)
	}
	benchPadText = out
}

// BenchmarkModelViewCells times composing a full Bubble Tea terminal frame in
// cell rendition at 100x30.
func BenchmarkModelViewCells(b *testing.B) {
	m := newModel(scripted{sample})
	m.graphic = false
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m.poll()
	var out string
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		out = m.View().Content
	}
	benchPadView = out
}
