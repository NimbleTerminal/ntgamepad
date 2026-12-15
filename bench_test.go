// Copyright (c) 2026 Neomantra Corp.

package ntgamepad

import "testing"

// Package-level sinks keep TinyGo's optimizer from removing benchmarked work.
var (
	benchState  State
	benchStates []State
	benchBool   bool
)

// BenchmarkJoydev times decoding an 8-event Linux /dev/input/js* poll (four
// stick axes, two triggers, two buttons) into a deadzone-adjusted State.
func BenchmarkJoydev(b *testing.B) {
	events := []byte{
		0, 0, 0, 0, 0x00, 0x40, joydevAxis, 0,
		0, 0, 0, 0, 0x00, 0xc0, joydevAxis, 1,
		0, 0, 0, 0, 0x00, 0x20, joydevAxis, 2,
		0, 0, 0, 0, 0x00, 0x60, joydevAxis, 3,
		0, 0, 0, 0, 0x00, 0xe0, joydevAxis, 4,
		0, 0, 0, 0, 0xff, 0x7f, joydevAxis, 5,
		0, 0, 0, 0, 1, 0, joydevButton, 0,
		0, 0, 0, 0, 1, 0, joydevButton, 5,
	}
	var dev joydev
	var s State
	b.ReportAllocs()
	b.SetBytes(int64(len(events)))
	b.ResetTimer()
	for b.Loop() {
		dev.feed(events)
		s = dev.state(0, "Xbox Wireless Controller").WithDeadzone(0)
	}
	benchState = s
}

// BenchmarkStandardState times mapping a 4-axis, 17-button W3C Standard
// Gamepad snapshot and applying the radial deadzone.
func BenchmarkStandardState(b *testing.B) {
	axes := []float64{0.42, -0.73, -0.18, 0.65}
	pressed := make([]bool, 17)
	values := make([]float64, 17)
	pressed[0], pressed[5], pressed[7], pressed[12] = true, true, true, true
	values[0], values[5], values[6], values[7], values[12] = 1, 1, 0.25, 0.85, 1
	var s State
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		s = standardState(0, "Xbox Wireless Controller", axes, pressed, values).WithDeadzone(0)
	}
	benchState = s
}

// BenchmarkSwitch2Report times parsing a Switch 2 USB input report 9 and
// applying factory stick calibration and the default deadzone.
func BenchmarkSwitch2Report(b *testing.B) {
	cal := switch2Calibration{
		left:  switch2StickFrom(switch2FlashPayload(unhex(b, switch2LeftFactoryReply)), nil),
		right: switch2StickFrom(switch2FlashPayload(unhex(b, switch2RightFactoryReply)), nil),
	}
	report := []byte{0x09, 0x35, 0x1b, 0x05, 0x11, 0x00, 0xd6, 0x29, 0xa4, 0x18, 0x36, 0x62}
	var s State
	b.ReportAllocs()
	b.SetBytes(int64(len(report)))
	b.ResetTimer()
	for b.Loop() {
		in, _ := switch2ParseReport(report)
		s = switch2State(0, in, cal).WithDeadzone(0)
	}
	benchState = s
}

// BenchmarkSwitch2Web times recognizing and mapping a Chromium Switch 2 Pro
// Controller snapshot without a standard browser mapping.
func BenchmarkSwitch2Web(b *testing.B) {
	const id = "Switch 2 Pro Controller (Vendor: 057e Product: 2069)"
	axes := []float64{0.35, 0.60, 0, -0.45, 0, 0.80}
	pressed := make([]bool, switch2WebButtons)
	pressed[0], pressed[5], pressed[11] = true, true, true
	var s State
	var ok bool
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		ok = isSwitch2Web(id, len(axes), len(pressed))
		s = switch2WebState(0, axes, pressed).WithDeadzone(0)
	}
	benchBool = ok
	benchState = s
}

// BenchmarkDualSenseEnhanced times parsing a DualSense Bluetooth enhanced
// report (0x31) into a deadzone-adjusted State.
func BenchmarkDualSenseEnhanced(b *testing.B) {
	report := unhex(b, dualSenseRestReport)
	report[1], report[2], report[3], report[4] = 190, 70, 95, 210
	report[5], report[6], report[8], report[9] = 40, 200, 0x21, 0x06
	var s State
	b.ReportAllocs()
	b.SetBytes(int64(len(report)))
	b.ResetTimer()
	for b.Loop() {
		in, _ := dualSenseParseEnhanced(report)
		s = dualSenseState(0, in).WithDeadzone(0)
	}
	benchState = s
}

// BenchmarkDualSenseSlotsAssign times reconciling two paired DualSense
// controllers across GameController.framework and HID samples into a reused
// destination slice.
func BenchmarkDualSenseSlotsAssign(b *testing.B) {
	var table slotTable
	var slots dualSenseSlots
	g1 := dualSenseSample{key: slotKey{1, 10}, state: State{Connected: true, Name: dualSenseName, Buttons: ButtonSouth}}
	h1 := dualSenseSample{key: slotKey{3, 20}, state: State{Connected: true, Name: dualSenseName, Buttons: ButtonSouth}}
	g2 := dualSenseSample{key: slotKey{1, 11}, state: State{Connected: true, Name: dualSenseName, Buttons: ButtonEast}}
	h2 := dualSenseSample{key: slotKey{3, 21}, state: State{Connected: true, Name: dualSenseName, Buttons: ButtonEast}}
	// Establish both pairs as a steady-state poll would see them.
	dst := make([]State, 0, MaxPads)
	dst = slots.assign(&table, []dualSenseSample{g1}, []dualSenseSample{h1}, true, dst[:0])
	dst = slots.assign(&table, []dualSenseSample{g1, g2}, []dualSenseSample{h1, h2}, true, dst[:0])

	gcBuf := make([]dualSenseSample, 2)
	hidBuf := make([]dualSenseSample, 2)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		gcBuf[0], gcBuf[1] = g1, g2
		hidBuf[0], hidBuf[1] = h1, h2
		dst = slots.assign(&table, gcBuf, hidBuf, true, dst[:0])
	}
	benchStates = dst
}

// BenchmarkWithDeadzone times radial thumbstick deadzone rescaling and button
// edge transitions on a connected State.
func BenchmarkWithDeadzone(b *testing.B) {
	prev := State{Connected: true, Buttons: ButtonSouth | ButtonL1}
	raw := State{
		Connected: true, Index: 0, Name: "Pad",
		LeftX: 0.45, LeftY: -0.62, RightX: -0.08, RightY: 0.09,
		LeftTrigger: 0.75, RightTrigger: 0.10,
		Buttons: ButtonEast | ButtonL1 | ButtonL2,
	}
	var s State
	var edges Button
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		s = raw.WithDeadzone(0)
		edges = s.JustPressed(prev) | s.JustReleased(prev)
	}
	benchState = s
	benchBool = edges != 0
}
