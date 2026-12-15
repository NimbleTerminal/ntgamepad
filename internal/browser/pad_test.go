// Copyright (c) 2026 Neomantra Corp.

package browser

import "testing"

type fakeVisitor []Pad

func (v fakeVisitor) VisitBrowserPads(fn func(Pad)) bool {
	for _, p := range v {
		fn(p)
	}
	return true
}

// Description formats axis/button counts, mapping, and whether the reader
// assigned a slot, ran out of slots, or skipped an unknown layout; Visit
// ignores readers that do not expose browser diagnostics.
func TestPadDescriptionAndVisit(t *testing.T) {
	cases := []struct {
		pad  Pad
		want string
	}{
		{
			Pad{Name: "Standard", Axes: 4, Buttons: 17, Standard: true, Supported: true, Slot: 0},
			"4 axes, 17 buttons · mapping standard · used in slot 0",
		},
		{
			Pad{Name: "Overflow", Axes: 4, Buttons: 17, Standard: true, Supported: true, Slot: -1},
			"4 axes, 17 buttons · mapping standard · skipped (all slots occupied)",
		},
		{
			Pad{Name: "Unknown", Axes: 6, Buttons: 12, Standard: false, Supported: false, Slot: -1},
			"6 axes, 12 buttons · mapping none · skipped (unknown mapping)",
		},
	}
	for _, tc := range cases {
		if got := tc.pad.Description(); got != tc.want {
			t.Fatalf("%s: got %q, want %q", tc.pad.Name, got, tc.want)
		}
	}
	if Visit(struct{}{}, func(Pad) { t.Fatal("unexpected visit") }) {
		t.Fatal("non-browser reader reported Visit = true")
	}
	var seen int
	if !Visit(fakeVisitor{{Name: "Pad", Slot: 1}}, func(p Pad) { seen += p.Slot }) || seen != 1 {
		t.Fatalf("Visit = %d, want 1", seen)
	}
}
