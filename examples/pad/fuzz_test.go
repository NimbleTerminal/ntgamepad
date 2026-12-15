// Copyright (c) 2026 Neomantra Corp.

package main

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"nimbleterminal.dev/ntgamepad"
)

// FuzzPadRender feeds arbitrary controller states and terminal dimensions to
// the pixel renderer, the cell renderer, and the Bubble Tea model. Neither
// rendition panics or overflows its bounds, and a disconnected State always
// draws unlit.
func FuzzPadRender(f *testing.F) {
	f.Add(true, 0, "Switch 2 Pro Controller", 0.8, 0.6, -1.0, -0.3, 1.0, 0.0, uint16(0x1f), 100, 30)
	f.Add(true, 3, "Pad\x00\x1b[31m", math.NaN(), math.Inf(1), math.Inf(-1), 50.0, -2.0, 9.0, uint16(0xffff), 12, 4)
	f.Add(false, -1, "", 1.0, -1.0, 1.0, -1.0, 1.0, 1.0, uint16(0xffff), 0, 0)
	f.Fuzz(func(t *testing.T, connected bool, index int, name string, lx, ly, rx, ry, lt, rt float64, buttons uint16, width, height int) {
		if len(name) > 256 {
			name = name[:256]
		}
		s := ntgamepad.State{
			Connected: connected,
			Index:     index,
			Name:      name,
			LeftX:     lx, LeftY: ly,
			RightX: rx, RightY: ry,
			LeftTrigger: lt, RightTrigger: rt,
			Buttons: ntgamepad.Button(buttons),
		}

		img := drawPad(s)
		if img.Bounds().Dx() != picW || img.Bounds().Dy() != picH {
			t.Fatalf("picture bounds = %v, want %dx%d", img.Bounds(), picW, picH)
		}
		if !connected && !bytes.Equal(img.Pix, drawPad(ntgamepad.State{}).Pix) {
			t.Fatal("disconnected State changed the picture rendition")
		}

		sheet := textPad(s)
		lines := strings.Split(ansi.Strip(sheet), "\n")
		if len(lines) != textH {
			t.Fatalf("cell sheet has %d rows, want %d", len(lines), textH)
		}
		for i, l := range lines {
			if w := ansi.StringWidth(l); w != textW {
				t.Fatalf("row %d is %d cells wide, want %d", i, w, textW)
			}
		}
		if !connected && sheet != textPad(ntgamepad.State{}) {
			t.Fatal("disconnected State changed the cell rendition")
		}

		w := min(240, max(-4, width))
		h := min(80, max(-4, height))
		m := newModel(scripted{s})
		m.Update(tea.WindowSizeMsg{Width: w, Height: h})
		m.Update(tickMsg(time.Now()))
		_ = m.View()
		m.Update(tea.KeyPressMsg{Code: 'g', Text: "g"})
		_ = m.View()
	})
}
