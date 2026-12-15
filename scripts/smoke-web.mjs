// Copyright (c) 2026 Neomantra Corp.
//
// Smoke-tests both built browser WebAssembly demos (web/demos/pad.wasm and
// web/demo.wasm) in Node against whichever web/wasm_exec.js shim (Go or
// TinyGo) was exported into web/.

import fs from 'node:fs';
import path from 'node:path';
import vm from 'node:vm';
import { webcrypto } from 'node:crypto';

const webDir = path.resolve(process.argv[2] ?? 'web');
const wasmExecSource = fs.readFileSync(path.join(webDir, 'wasm_exec.js'), 'utf8');
const padWasmBytes = fs.readFileSync(path.join(webDir, 'demos', 'pad.wasm'));
const demoWasmBytes = fs.readFileSync(path.join(webDir, 'demo.wasm'));

function makePad() {
  const buttons = Array.from({ length: 17 }, (_, i) => ({
    pressed: i === 0,
    value: i === 0 ? 1 : 0,
  }));
  return {
    index: 0,
    id: 'Smoke Test Controller',
    mapping: 'standard',
    connected: true,
    axes: [0.5, -0.25, 0, 0],
    buttons,
  };
}

function makeSandbox(extra = {}) {
  const timers = new Set();
  const intervals = new Set();
  const sandbox = {
    console,
    TextEncoder,
    TextDecoder,
    Uint8Array,
    Int8Array,
    Uint16Array,
    Int16Array,
    Uint32Array,
    Int32Array,
    Float32Array,
    Float64Array,
    BigInt64Array,
    BigUint64Array,
    ArrayBuffer,
    DataView,
    WebAssembly,
    performance,
    crypto: webcrypto,
    Date,
    Math,
    Object,
    Array,
    String,
    Number,
    Boolean,
    Error,
    TypeError,
    RangeError,
    Promise,
    Map,
    Set,
    WeakMap,
    Symbol,
    Reflect,
    process: undefined,
    require: undefined,
    fs: {
      constants: { O_WRONLY: -1, O_RDWR: -1, O_CREAT: -1, O_TRUNC: -1, O_APPEND: -1, O_EXCL: -1 },
      writeSync(fd, buf) {
        return buf.length;
      },
      write(fd, buf, offset, length, position, callback) {
        callback(null, length);
      },
      chmod(p, mode, cb) { cb(new Error('ENOSYS')); },
      chown(p, uid, gid, cb) { cb(new Error('ENOSYS')); },
      close(fd, cb) { cb(new Error('ENOSYS')); },
      fchmod(fd, mode, cb) { cb(new Error('ENOSYS')); },
      fchown(fd, uid, gid, cb) { cb(new Error('ENOSYS')); },
      fstat(fd, cb) { cb(new Error('ENOSYS')); },
      fsync(fd, cb) { cb(null); },
      ftruncate(fd, len, cb) { cb(new Error('ENOSYS')); },
      lchown(p, uid, gid, cb) { cb(new Error('ENOSYS')); },
      link(p, dst, cb) { cb(new Error('ENOSYS')); },
      lstat(p, cb) { cb(new Error('ENOSYS')); },
      mkdir(p, perm, cb) { cb(new Error('ENOSYS')); },
      open(p, flags, mode, cb) { cb(new Error('ENOSYS')); },
      read(fd, buffer, offset, length, position, cb) { cb(new Error('ENOSYS')); },
      readdir(p, cb) { cb(new Error('ENOSYS')); },
      readlink(p, cb) { cb(new Error('ENOSYS')); },
      rename(from, to, cb) { cb(new Error('ENOSYS')); },
      rmdir(p, cb) { cb(new Error('ENOSYS')); },
      stat(p, cb) { cb(new Error('ENOSYS')); },
      symlink(p, link, cb) { cb(new Error('ENOSYS')); },
      truncate(p, len, cb) { cb(new Error('ENOSYS')); },
      unlink(p, cb) { cb(new Error('ENOSYS')); },
      utimes(p, atime, mtime, cb) { cb(new Error('ENOSYS')); },
    },
    setTimeout(fn, ms, ...args) {
      const id = setTimeout(() => {
        timers.delete(id);
        fn(...args);
      }, ms);
      timers.add(id);
      return id;
    },
    clearTimeout(id) {
      timers.delete(id);
      clearTimeout(id);
    },
    setInterval(fn, ms, ...args) {
      const id = setInterval(fn, ms, ...args);
      intervals.add(id);
      return id;
    },
    clearInterval(id) {
      intervals.delete(id);
      clearInterval(id);
    },
    navigator: {
      getGamepads: () => [makePad()],
    },
    ...extra,
  };
  sandbox.globalThis = sandbox;
  sandbox.window = sandbox;
  sandbox.self = sandbox;
  const ctx = vm.createContext(sandbox);
  vm.runInContext(wasmExecSource, ctx, { filename: 'wasm_exec.js' });
  const cleanup = () => {
    for (const id of timers) clearTimeout(id);
    for (const id of intervals) clearInterval(id);
    timers.clear();
    intervals.clear();
  };
  return { sandbox, ctx, cleanup };
}

async function smokePlainDemo() {
  const els = { pads: { innerHTML: '' }, browser: { innerHTML: '' } };
  let rafQueue = [];
  const { sandbox, ctx, cleanup } = makeSandbox({
    document: { getElementById: id => els[id] },
    requestAnimationFrame(fn) {
      rafQueue.push(fn);
      return rafQueue.length;
    },
  });
  try {
    const go = vm.runInContext('new Go()', ctx);
    const { instance } = await WebAssembly.instantiate(demoWasmBytes, go.importObject);
    go.run(instance);
    for (let i = 0; i < 3 && rafQueue.length > 0; i++) {
      const fn = rafQueue.shift();
      fn(i * 16);
    }
    if (!els.pads.innerHTML.includes('Smoke Test Controller') || !els.pads.innerHTML.includes('Pad 0')) {
      throw new Error(`plain demo did not render controller state: ${els.pads.innerHTML}`);
    }
    if (!els.browser.innerHTML.includes('used in slot 0')) {
      throw new Error(`plain demo did not render browser diagnostics: ${els.browser.innerHTML}`);
    }
  } finally {
    cleanup();
  }
}

async function smokeBoobaPadDemo() {
  const { sandbox, ctx, cleanup } = makeSandbox();
  let go;
  try {
    go = vm.runInContext('new Go()', ctx);
    const { instance } = await WebAssembly.instantiate(padWasmBytes, go.importObject);
    go.run(instance);

    const deadline = Date.now() + 5000;
    while (typeof sandbox.bubbletea_read !== 'function') {
      if (Date.now() > deadline) throw new Error('timed out waiting for booba WASM bridge');
      await new Promise(r => setTimeout(r, 10));
    }
    sandbox.bubbletea_resize(100, 30);
    // Switch to cell rendition ('g') so the controller text and header appear in terminal output.
    sandbox.bubbletea_write('g');

    let output = '';
    while (!output.includes('Smoke Test Controller') || !output.includes('Select')) {
      if (Date.now() > deadline) {
        throw new Error(`timed out waiting for pad TUI frame; output so far:\n${output.slice(-400)}`);
      }
      output += sandbox.bubbletea_read() || '';
      await new Promise(r => setTimeout(r, 15));
    }

    sandbox.bubbletea_write('q');
    while (sandbox.bubbletea_exited !== true) {
      if (Date.now() > deadline) throw new Error('timed out waiting for clean Bubble Tea quit');
      await new Promise(r => setTimeout(r, 10));
    }
    output += sandbox.bubbletea_final || '';
    if (go._scheduledTimeouts) go._scheduledTimeouts.forEach(t => clearTimeout(t));
    if (go._scheduledWakeup !== undefined) clearTimeout(go._scheduledWakeup);
  } finally {
    cleanup();
  }
}

await smokePlainDemo();
await smokeBoobaPadDemo();
