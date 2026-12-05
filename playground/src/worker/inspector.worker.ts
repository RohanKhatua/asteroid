// Runs the Go-compiled interpreter off the main thread. The page kills
// and replaces this worker if a run takes too long, so a hang in the
// interpreter can't freeze the tab.

import './wasm_exec-shim';
import wasmUrl from '../wasm/asteroid.wasm?url';
import type { InspectResult } from '../lib/types';

export type Request = { id: number; source: string; evaluate: boolean };
export type Response =
  | { id: number; ok: true; result: InspectResult; ms: number }
  | { id: number; ok: false; error: string; dead?: boolean };
export type Ready = { ready: true } | { ready: false; error: string };

declare global {
  // Defined by cmd/wasm once the Go program starts.
  var asteroidInspect: ((source: string, evaluate?: boolean) => string) | undefined;
}

// Set if the Go program exits (it only would after a fatal runtime error);
// the page then replaces this worker.
let exited = false;

const loaded = (async () => {
  const go = new Go();
  const { instance } = await WebAssembly.instantiateStreaming(fetch(wasmUrl), go.importObject);
  void go.run(instance).finally(() => (exited = true));
  if (!globalThis.asteroidInspect) throw new Error('the wasm module did not register asteroidInspect');
})();

loaded.then(
  () => postMessage({ ready: true } satisfies Ready),
  (e: unknown) => postMessage({ ready: false, error: String(e) } satisfies Ready),
);

addEventListener('message', async (event: MessageEvent<Request>) => {
  const { id, source, evaluate } = event.data;
  try {
    await loaded;
    if (exited) {
      postMessage({ id, ok: false, error: 'The interpreter stopped; restarting it.', dead: true } satisfies Response);
      return;
    }
    const started = performance.now();
    const json = globalThis.asteroidInspect!(source, evaluate);
    const ms = performance.now() - started;
    const parsed = JSON.parse(json) as InspectResult | { error: string };
    if ('error' in parsed) throw new Error(parsed.error);
    postMessage({ id, ok: true, result: parsed, ms } satisfies Response);
  } catch (e) {
    postMessage({ id, ok: false, error: e instanceof Error ? e.message : String(e) } satisfies Response);
  }
});
