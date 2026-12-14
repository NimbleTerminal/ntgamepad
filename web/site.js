// ntgamepad - Copyright (c) 2026 Neomantra Corp.
import { BoobaTerminal, parseRendererFromURL } from './booba/booba.js';

const status = document.querySelector('#status');
function failed(error) {
  status.dataset.error = '';
  status.textContent = `Could not run the demo: ${error.message}. Try Restart.`;
  console.error(error);
}
async function main() {
  const go = new Go();
  const clearGoTimers = () => {
    go._scheduledTimeouts?.forEach(timer => clearTimeout(timer));
    if (go._scheduledWakeup !== undefined) {
      clearTimeout(go._scheduledWakeup);
      go._scheduledWakeup = undefined;
    }
  };
  let exitCode;
  go.exit = code => {
    exitCode = code;
    clearGoTimers();
  };
  const response = await fetch('demos/pad.wasm');
  if (!response.ok) throw new Error(`Download failed (${response.status})`);
  const { instance } = await WebAssembly.instantiateStreaming(response, go.importObject);

  const terminal = new BoobaTerminal('terminal', { renderer: parseRendererFromURL() });
  await terminal.init();
  window.addEventListener('pagehide', () => { clearGoTimers(); terminal.dispose(); }, { once: true });
  let disconnectMessage;
  const disconnected = new Promise(resolve => {
    terminal.onStatusChange = (state, detail) => {
      if (state === 'disconnected') {
        disconnectMessage = detail;
        resolve();
      }
    };
  });

  window.bubbletea_exited = false;
  const finished = go.run(instance);
  if (!go.exited) {
    terminal.connectWasm();
    terminal.focus();
    status.textContent = 'Running locally in your browser. No terminal server required.';
    await Promise.race([finished, disconnected]);
  } else {
    await finished;
  }
  clearGoTimers();

  const code = exitCode ?? (go.exited ? (go.exitCode ?? 0) : 0);
  if (code !== 0) throw new Error(`WASM exited with code ${code}`);
  if (!go.exited && window.bubbletea_exited !== true) {
    throw new Error(disconnectMessage || 'WASM session disconnected unexpectedly');
  }
  status.textContent = 'Session ended. Choose Restart to run again.';
}
main().catch(failed);
