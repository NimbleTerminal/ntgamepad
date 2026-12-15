// Copyright (c) 2026 Neomantra Corp.

package ntgamepad

import (
	"math"
	"strings"
	"testing"
)

// inRange fails the test unless s is a State a caller may rely on: sticks in
// [-1, 1], triggers in [0, 1], nothing NaN.
func inRange(t *testing.T, s State) {
	t.Helper()
	for name, v := range map[string]float64{"LeftX": s.LeftX, "LeftY": s.LeftY, "RightX": s.RightX, "RightY": s.RightY} {
		if !(v >= -1 && v <= 1) {
			t.Fatalf("%s = %v, outside [-1, 1]", name, v)
		}
	}
	for name, v := range map[string]float64{"LeftTrigger": s.LeftTrigger, "RightTrigger": s.RightTrigger} {
		if !(v >= 0 && v <= 1) {
			t.Fatalf("%s = %v, outside [0, 1]", name, v)
		}
	}
}

// FuzzJoydev feeds a Linux joystick device arbitrary bytes, split anywhere
// as reads may be. It never panics, uses only whole events, ends in the same
// state however the bytes were split, and reports a State in range.
func FuzzJoydev(f *testing.F) {
	f.Add([]byte{0, 0, 0, 0, 0xff, 0x7f, 0x02, 0x00, 0, 0, 0, 0, 1, 0, 0x81, 0x03}, 5)
	f.Add([]byte{1, 2, 3}, 1)
	f.Add([]byte{1, 2}, math.MinInt)
	f.Add([]byte{0, 0, 0, 0, 0x00, 0x80, 0x02, 0xff, 0, 0, 0, 0, 1, 0, 0x01, 0xff}, 9)
	f.Fuzz(func(t *testing.T, data []byte, split int) {
		var whole joydev
		if used := whole.feed(data); used != len(data)/joydevEventSize*joydevEventSize {
			t.Fatalf("feed used %d of %d bytes", used, len(data))
		}
		inRange(t, whole.state(0, ""))

		// The same bytes arriving in two reads, with the partial event kept.
		split %= len(data) + 1
		if split < 0 {
			split = -split
		}
		var parts joydev
		used := parts.feed(data[:split])
		rest := append(append([]byte(nil), data[used:split]...), data[split:]...)
		parts.feed(rest)
		if parts.state(0, "") != whole.state(0, "") {
			t.Fatalf("split at %d changed the state: %+v, want %+v", split, parts.state(0, ""), whole.state(0, ""))
		}
	})
}

// FuzzStandardState maps arbitrary browser gamepad arrays. It never panics
// or indexes past a short array, and reports a State in range.
func FuzzStandardState(f *testing.F) {
	f.Add([]byte{1, 0, 1}, 0.5, -2.0, math.NaN(), math.Inf(1), 0.4, 7.0)
	f.Add([]byte{}, 0.0, 0.0, 0.0, 0.0, 0.0, 0.0)
	f.Fuzz(func(t *testing.T, down []byte, a0, a1, a2, a3, v6, v7 float64) {
		pressed := make([]bool, len(down))
		values := make([]float64, len(down))
		for i, b := range down {
			pressed[i] = b&1 != 0
			values[i] = float64(b) / 128
		}
		if len(values) > standardRightTrigger {
			values[standardLeftTrigger], values[standardRightTrigger] = v6, v7
		}
		axes := []float64{a0, a1, a2, a3}
		for n := 0; n <= len(axes); n++ {
			s := standardState(1, "pad", axes[:n], pressed, values)
			inRange(t, s)
			if !s.Connected || s.Index != 1 {
				t.Fatalf("identity = %+v", s)
			}
			inRange(t, s.WithDeadzone(a0))
		}
	})
}

// FuzzSwitch2 decodes arbitrary bytes as the Switch 2 pad's flash replies and
// input report. Arbitrary calibration data still yields a State in range, and
// a report is accepted only when it is report 9 and long enough.
func FuzzSwitch2(f *testing.F) {
	f.Add(unhex(f, switch2LeftFactoryReply), unhex(f, switch2RestReport))
	f.Add([]byte{0xb6, 0x47, 0x87, 0x8e, 0x36, 0x66, 0x86, 0xa6, 0x64}, []byte{9, 0x35, 0x1b, 1, 8, 0, 0xd6, 0x27, 0x8c, 0x79, 0x38, 0x81})
	f.Add([]byte{}, []byte{})
	f.Add([]byte{0xb2, 0xa1, 0, 0, 0, 0, 0, 0, 0, 0, 0}, []byte{9})
	f.Fuzz(func(t *testing.T, flash, report []byte) {
		cal := switch2Calibration{
			left:  switch2StickFrom(switch2FlashPayload(flash), flash),
			right: switch2StickFrom(flash, switch2FlashPayload(flash)),
		}
		_ = switch2ParseStick(flash)
		in, ok := switch2ParseReport(report)
		if ok != (len(report) >= 12 && report[0] == switch2ReportPro) {
			t.Fatalf("report of %d bytes accepted: %v", len(report), ok)
		}
		if in.lx > 0xfff || in.ly > 0xfff || in.rx > 0xfff || in.ry > 0xfff {
			t.Fatalf("a stick reading exceeds 12 bits: %+v", in)
		}
		inRange(t, switch2State(0, in, cal))
		inRange(t, switch2State(0, switch2Input{buttons: 0xffffffff, lx: 0xffff, ly: 0, rx: 0xfff, ry: 1}, cal))
	})
}

// FuzzSwitch2Web exercises ID recognition and browser mapping with independent
// button and axis arrays, including partial arrays and non-finite readings.
func FuzzSwitch2Web(f *testing.F) {
	f.Add("Switch 2 Pro Controller (Vendor: 057e Product: 2069)", []byte{127, 128, 0, 25, 0, 190}, make([]byte, 21), 0.9)
	f.Add("057e-2069-Switch 2 Pro Controller", []byte{127, 128, 25, 190}, make([]byte, 21), 0.0)
	f.Add("", []byte{0}, []byte{}, math.NaN())
	f.Add("", []byte{}, []byte{}, math.Inf(-1))
	f.Fuzz(func(t *testing.T, id string, raw, buttons []byte, x float64) {
		axes := make([]float64, min(len(raw), 8))
		for i := range axes {
			axes[i] = (float64(raw[i]) - 128) / 127
		}
		if len(axes) > 0 {
			axes[0] = x
		}
		down := make([]bool, min(len(buttons), 32))
		for i := range down {
			down[i] = buttons[i]&1 != 0
		}
		lower := strings.ToLower(id)
		want := (len(axes) == 4 || len(axes) == 6) && len(buttons) == 21 &&
			strings.Contains(lower, "057e") && strings.Contains(lower, "2069")
		if isSwitch2Web(id, len(axes), len(buttons)) != want {
			t.Fatalf("unexpected recognition for %q, %d axes, %d buttons", id, len(axes), len(buttons))
		}
		s := switch2WebState(0, axes, down)
		inRange(t, s)
		if len(axes) == 6 {
			firefox := []float64{axes[0], axes[1], axes[3], axes[5]}
			if s != switch2WebState(0, firefox, down) {
				t.Fatal("Chromium and Firefox disagree for equivalent stick inputs")
			}
		}
	})
}

// FuzzDualSense checks that short enhanced reports are rejected, axes stay
// in range for both enhanced Bluetooth reports and raw Report 1 HID inputs,
// and the trigger buttons follow travel even if their bits differ.
func FuzzDualSense(f *testing.F) {
	f.Add(unhex(f, dualSenseRestReport), uint8(8), uint32(0))
	f.Add(make([]byte, 10), uint8(0), uint32(0xffffffff))
	f.Add([]byte{0xd1, 0, 255, 255, 0, 127, 128, 0, 15, 0xff, 0xff}, uint8(255), uint32(0x12345))
	f.Fuzz(func(t *testing.T, report []byte, rawHat uint8, rawButtons uint32) {
		var rawIn dualSenseInput
		if len(report) >= 6 {
			rawIn = dualSenseInput{
				lx: report[0], ly: report[1], rx: report[2], ry: report[3],
				l2: report[4], r2: report[5], hat: rawHat, buttons: rawButtons,
			}
		} else {
			rawIn = dualSenseInput{hat: rawHat, buttons: rawButtons}
		}
		rawState := dualSenseState(0, rawIn)
		inRange(t, rawState)
		if rawState.Pressed(ButtonL2) != (rawIn.l2 >= 128) || rawState.Pressed(ButtonR2) != (rawIn.r2 >= 128) {
			t.Fatalf("raw trigger bytes %d, %d produced buttons %016b", rawIn.l2, rawIn.r2, rawState.Buttons)
		}

		in, ok := dualSenseParseEnhanced(report)
		if ok != (len(report) >= 11) {
			t.Fatalf("enhanced report of %d bytes accepted: %v", len(report), ok)
		}
		if !ok {
			return
		}
		s := dualSenseState(0, in)
		inRange(t, s)
		if s.Pressed(ButtonL2) != (report[5] >= 128) || s.Pressed(ButtonR2) != (report[6] >= 128) {
			t.Fatalf("trigger bytes %d, %d produced buttons %016b", report[5], report[6], s.Buttons)
		}
	})
}

// FuzzUSBBulkEndpoints walks arbitrary bytes as a USB configuration
// descriptor. It never panics or loops, and any endpoints it reports have
// the direction it says.
func FuzzUSBBulkEndpoints(f *testing.F) {
	f.Add([]byte{9, 4, 1, 0, 2, 0xff, 0, 0, 0, 7, 5, 0x02, 2, 0x40, 0, 0, 7, 5, 0x82, 2, 0x40, 0, 0}, byte(1))
	f.Add([]byte{0}, byte(0))
	f.Add([]byte{2, 5, 2, 4}, byte(2))
	f.Fuzz(func(t *testing.T, config []byte, iface byte) {
		in, out, ok := usbBulkEndpoints(config, iface)
		if ok && (in&0x80 == 0 || out&0x80 != 0) {
			t.Fatalf("endpoints in %#x out %#x have the wrong direction", in, out)
		}
	})
}

// FuzzStateDeadzone exercises State.WithDeadzone and button edge queries on
// raw unclamped State values, including NaN, infinities, and extreme thresholds.
func FuzzStateDeadzone(f *testing.F) {
	f.Add(true, 0.1, -0.05, 0.8, -0.6, 0.5, 1.2, 0.0, uint16(ButtonSouth|ButtonL2), true, uint16(ButtonSouth|ButtonEast))
	f.Add(true, math.NaN(), math.Inf(1), math.Inf(-1), 1e308, -1.0, math.NaN(), math.NaN(), uint16(0xffff), false, uint16(0x5555))
	f.Add(false, 1.0, 1.0, -1.0, -1.0, 1.0, 1.0, 0.99, uint16(ButtonNorth), true, uint16(ButtonNorth|ButtonWest))
	f.Fuzz(func(t *testing.T, connected bool, lx, ly, rx, ry, lt, rt, dz float64, buttons uint16, prevConnected bool, prevButtons uint16) {
		s := State{
			Connected: connected,
			LeftX:     lx, LeftY: ly,
			RightX: rx, RightY: ry,
			LeftTrigger: lt, RightTrigger: rt,
			Buttons: Button(buttons),
		}
		prev := State{Connected: prevConnected, Buttons: Button(prevButtons)}

		d := s.WithDeadzone(dz)
		inRange(t, d)
		if mag := math.Hypot(d.LeftX, d.LeftY); mag > 1+1e-9 {
			t.Fatalf("left stick magnitude = %v, exceeds 1", mag)
		}
		if mag := math.Hypot(d.RightX, d.RightY); mag > 1+1e-9 {
			t.Fatalf("right stick magnitude = %v, exceeds 1", mag)
		}
		effDZ := dz
		if !(effDZ > 0) {
			effDZ = DefaultDeadzone
		} else if effDZ >= 0.95 {
			effDZ = 0.95
		}
		if math.Hypot(clamp(lx, -1, 1), clamp(ly, -1, 1)) <= effDZ && (d.LeftX != 0 || d.LeftY != 0) {
			t.Fatalf("left stick (%v, %v) survived deadzone %v as (%v, %v)", lx, ly, effDZ, d.LeftX, d.LeftY)
		}

		jp, jr := s.JustPressed(prev), s.JustReleased(prev)
		if jp&jr != 0 {
			t.Fatalf("JustPressed %016b overlaps JustReleased %016b", jp, jr)
		}
		if !s.Connected && (jp != 0 || s.Pressed(ButtonSouth)) {
			t.Fatalf("disconnected pad reported pressed state: jp=%016b", jp)
		}
		for bit := Button(1); bit != 0; bit <<= 1 {
			if jp&bit != 0 && !s.Pressed(bit) {
				t.Fatalf("JustPressed bit %016b is not Pressed", bit)
			}
			if jr&bit != 0 && (!prev.Pressed(bit) || s.Pressed(bit)) {
				t.Fatalf("JustReleased bit %016b disagrees with Pressed transition", bit)
			}
		}
	})
}

// FuzzDualSenseSlots drives multi-poll sequences of framework, HID, and other
// controller arrivals, departures, and main-thread transitions. Assigned slots
// stay in [0, MaxPads), distinct, stable while connected, and free once empty.
func FuzzDualSenseSlots(f *testing.F) {
	f.Add([]byte{
		0, 0, 1, 0,
		0, 1, 1, 1,
		0, 3, 3, 3,
		1, 2, 0, 1,
		0, 0, 0, 1,
	})
	f.Add([]byte{3, 0x3f, 0x3f, 0xff, 0, 0x15, 0x2a, 0x06})
	f.Fuzz(func(t *testing.T, script []byte) {
		if len(script) > 256 {
			script = script[:256]
		}
		var table slotTable
		var slots dualSenseSlots
		var otherHeld [MaxPads]bool
		// Track the slot assigned to each physical GC or HID key while it stays present.
		gcSlot := map[uint64]int{}
		hidSlot := map[uint64]int{}

		for off := 0; off+4 <= len(script); off += 4 {
			otherMask, gcMask, hidMask, flags := script[off], script[off+1], script[off+2], script[off+3]

			// Claim or release up to 3 non-DualSense pads in the shared slotTable.
			otherSlots := map[int]bool{}
			for id := uint64(0); id < 3; id++ {
				k := slotKey{kind: 9, id: id + 1}
				want := otherMask&(1<<id) != 0
				if !want && otherHeld[id] {
					table.release(k)
					otherHeld[id] = false
				}
				if want {
					if s, ok := table.claim(k); ok {
						otherHeld[id] = true
						otherSlots[s] = true
					}
				}
			}

			build := func(kind uint8, mask, orderFlag, dupFlag, zeroFlag byte) ([]dualSenseSample, map[uint64]bool) {
				var out []dualSenseSample
				present := map[uint64]bool{}
				for i := range 6 {
					idx := i
					if orderFlag != 0 {
						idx = 5 - i
					}
					if mask&(1<<idx) == 0 {
						continue
					}
					id := uint64(idx + 1)
					present[id] = true
					s := dualSenseSample{
						key:   slotKey{kind: kind, id: id},
						state: State{Connected: true, Index: 99, Name: dualSenseName, Buttons: Button(1 << idx)},
					}
					out = append(out, s)
					if dupFlag != 0 && len(out) == 1 {
						out = append(out, s)
					}
				}
				if zeroFlag != 0 {
					out = append(out, dualSenseSample{state: State{Connected: true}})
				}
				return out, present
			}

			gc, gcPresent := build(1, gcMask, flags&2, flags&8, flags&16)
			hid, hidPresent := build(3, hidMask, flags&4, flags&32, flags&64)
			for id := range gcSlot {
				if !gcPresent[id] {
					delete(gcSlot, id)
				}
			}
			for id := range hidSlot {
				if !hidPresent[id] {
					delete(hidSlot, id)
				}
			}

			out := slots.assign(&table, gc, hid, flags&1 != 0, nil)
			seen := map[int]bool{}
			for _, st := range out {
				if st.Index < 0 || st.Index >= MaxPads {
					t.Fatalf("slot %d outside [0, %d)", st.Index, MaxPads)
				}
				if seen[st.Index] {
					t.Fatalf("duplicate DualSense slot %d in %+v", st.Index, out)
				}
				if otherSlots[st.Index] {
					t.Fatalf("DualSense slot %d collides with non-DualSense slot", st.Index)
				}
				seen[st.Index] = true
			}

			// Any transport key currently assigned to a slot must keep that slot
			// on subsequent polls until it disconnects.
			for sIdx, sl := range slots {
				if sl.owner == (slotKey{}) {
					continue
				}
				if sl.gc != (slotKey{}) && gcPresent[sl.gc.id] {
					if prev, ok := gcSlot[sl.gc.id]; ok && prev != sIdx {
						t.Fatalf("GC pad %d moved from slot %d to %d", sl.gc.id, prev, sIdx)
					}
					gcSlot[sl.gc.id] = sIdx
				}
				if sl.hid != (slotKey{}) && hidPresent[sl.hid.id] {
					if prev, ok := hidSlot[sl.hid.id]; ok && prev != sIdx {
						t.Fatalf("HID pad %d moved from slot %d to %d", sl.hid.id, prev, sIdx)
					}
					hidSlot[sl.hid.id] = sIdx
				}
			}
		}

		// Disconnect everything and verify no slots leaked in slotTable.
		for id := uint64(0); id < 3; id++ {
			table.release(slotKey{kind: 9, id: id + 1})
		}
		if out := slots.assign(&table, nil, nil, true, nil); len(out) != 0 {
			t.Fatalf("empty poll returned %+v", out)
		}
		for want := range MaxPads {
			got, ok := table.claim(slotKey{kind: 7, id: uint64(want + 1)})
			if !ok || got != want {
				t.Fatalf("after disconnect, claim %d = (%d, %v), want (%d, true)", want, got, ok, want)
			}
		}
	})
}
