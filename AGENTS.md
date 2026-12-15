# Working on ntgamepad

Rules and invariants for agents and humans changing this repository. To *use*
ntgamepad, read the README and the package documentation
(`go doc nimbleterminal.dev/ntgamepad`).

## Overview

`ntgamepad` (`nimbleterminal.dev/ntgamepad`) polls game controllers from Go,
in a terminal, a native window, or the browser, and reports every controller
in one layout. The library is the root package; `cmd/ntgamepad-probe` is the
hardware check; `cmd/ntgamepad-web` is the plain HTML browser demo;
`examples/` is a separate module with the terminal and booba controller
viewer; `internal/browser` shares browser diagnostics with both demos without
widening the public API.

## Core constraints

- **No cgo.** Everything builds with `CGO_ENABLED=0` for macOS, Linux,
  Windows and `js/wasm`. System libraries are reached through goffi, on
  macOS under standard Go only (`!tinygo`); `task cross` holds that the
  others do not link it, and TinyGo on macOS falls back to `gamepad_other.go`.
- **Dependencies**: the library depends on goffi and nothing else. Bubble
  Tea, booba and ntpicture belong to `examples/`, a module of its own. Keep
  `go.mod` on Go 1.26.x (`goffi v0.6.8`) while TinyGo 0.45 targets Go <= 1.26.
  Every TinyGo task requires a TinyGo release of 0.45.0 or newer
  (`TINYGO_MIN` / `task tinygo:version`), rejecting older releases and
  development builds.
- **One layout.** Every platform reports the W3C Standard Gamepad: sticks in
  [-1, 1] with +X right and **+Y up**, triggers in [0, 1], sixteen buttons.
  Buttons are named by position (`ButtonSouth`), never by the letter a
  maker prints on them. A control with no place in the layout is dropped,
  and its driver says so.
- **Polls never block and never panic.** A poll does no device I/O that can
  wait. What a device or a browser hands over is untrusted: short, long,
  missing, of the wrong type, or denied by permissions policy. Decoders hold
  values in range and return `false` for what they cannot read.
- **Decoding is plain Go; transport is per platform.** What a report's bytes
  mean—and pure-Go slot reconciliation (`slots.go`, `dualsense_slots.go`)—lives
  in untagged files (`switch2.go`, `dualsense.go`, `joydev.go`, `standard.go`)
  with tests that run everywhere. Opening the device and reading it lives in a
  tagged file (`gamepad_darwin.go`, `hid_darwin.go`, `gamepad_linux.go`,
  `gamepad_js.go`). A new platform for a pad is a new transport, not a new
  decoder.
- **Slots are stable.** `State.Index` is a slot a controller keeps while it
  stays connected, below `MaxPads`, distinct, and results come back in slot
  order—across browser indices `>= MaxPads`, transient browser access denials,
  and macOS HID/framework handoffs. One physical pad is reported once,
  whichever path sees it; when pairing multiple identical pads is ambiguous,
  keep existing slot assignments rather than guessing.
- **macOS, the main thread.** The system framework shows controllers only to
  a program whose main thread runs the main run loop. The package pins the
  main goroutine to the main thread in `init` and pumps the loop from polls
  made on it. Do not move that pump off the main thread, do not add a second
  `init` that unlocks it, never hold a package mutex while pumping (callbacks
  may call `Notes()`, `Close()`, or poll a reader), and guard against
  re-entering the pump during a nested poll. The HID drivers serve pads the
  framework does not support and programs that poll from another goroutine.
- **Notes.** `Notes()` is for the developer and tracks current conditions
  (clearing transient errors such as denied access once a poll recovers). A
  `NoteCode` is stable once released: never rename one or change what it
  means; add a new one. Texts are English sentences, may be reworded, and are
  not translated.
- **License header**: every Go file starts with
  `// Copyright (c) 2026 Neomantra Corp.`

## Claims about hardware

Controllers behave as the hardware does, not as the code reads. Keep what
has been tried apart from what has only been compiled:

- The README's table says, for each platform and controller, what someone
  saw with the probe. Add a row when you try one; do not write "works" for a
  path nobody has run with the pad in their hands.
- Check a result against a control before believing it. A controller that
  has gone to sleep reads exactly like a driver that does not work: run the
  probe, or another path known to see the pad, in the same sitting.
- Bytes captured from a real pad go into the tests as hex, and
  `docs/SOURCES.md` records which pad, system and date they came from, and
  where each protocol was learned.

## Verification

- `task ci` is the gate: format, tidy, vet for six targets, the tests of the
  library and of `examples/`, on Unix when Node is installed `task test:wasm`
  (Go's Node runner is a shell script, skipped on Windows), and when TinyGo
  (>= 0.45.0) is installed `task check:tinygo` (native `-gc=precise
  -tags="runtime_asserts noasm"` and `-gc=boehm -tags=noasm`, `js/wasm
  -gc=boehm`, `wasip1`/`wasip2`, Linux cross-build, and browser WASM builds;
  `-tags=noasm` keeps `golang.org/x/image/vector` in `examples/pad` portable on
  `amd64`).
- `task test:wasm` and `task test:tinygo` run the browser reader itself,
  compiled to WebAssembly with Go and TinyGo (`-gc=boehm`), in Node against a
  made-up `navigator.getGamepads` (and `test:tinygo` also runs native and WASI
  tests). Touching `gamepad_js.go` without them is unverified.
- `task fuzz-smoke` discovers and runs every `Fuzz*` target in `.` and
  `examples/pad` briefly. Everything that decodes bytes from a device or a
  browser, reconciles controller slots, or renders untrusted `State` values
  has one; keep seeds under ~1 KB so fleet minimization stays fast.
- `task bench` times the decoder, slot-reconciliation, and viewer benchmarks
  across Go natively, TinyGo natively (`-opt=2 -gc=boehm`), Go's WebAssembly
  (`js` and `wasip1`), and TinyGo's (`-opt=2 -gc=boehm`), writing
  `dist/bench/` and comparing toolchains with `benchstat` when installed. Keep
  benchmark results in package variables so TinyGo does not eliminate unused
  work, and hold library poll paths at zero allocations.
- `task web:build` builds both browser demos (`examples/pad` via booba and
  `cmd/ntgamepad-web`), and `task web:check` smoke-tests both built `.wasm`
  binaries in Node against the exported `web/wasm_exec.js`. Pass
  `TOOLCHAIN=tinygo` for TinyGo (`-target=wasm -opt=2 -gc=boehm -no-debug`,
  paired with `booba-assets --toolchain tinygo`); keep `web/site.js`
  compatible with both `wasm_exec.js` lifecycles.
- `task probe` and `task pad` are the checks with a controller attached.
- Tests state the behaviour they hold, in a comment, and never call `Open`
  to mean "a controller is there": hardware is absent in CI.

## Conventions

- Document a behaviour or API change in `CHANGELOG.md` and the README.
- Open work lives in `ROADMAP.md`; a prompt an item points to is in
  `docs/prompts/`.
- Do not track built binaries or generated web assets (`task web:clean`).
- Do not commit, push, tag, or release unless asked.
