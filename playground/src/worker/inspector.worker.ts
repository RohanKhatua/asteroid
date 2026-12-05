// Runs the Go-compiled lexer and parser off the main thread. The page kills
// and replaces this worker if a run takes too long, so a hang in the
// interpreter can't freeze the tab.

import './wasm_exec-shim';
import wasmUrl from '../wasm/asteroid.wasm?url';
import type { InspectResult } from '../lib/types';

export type Request = { id: number; source: string };
export type Response =
  | { id: number; ok: true; result: InspectResult; ms: number }
  | { id: number; ok: false; error: string };
export type Ready = { ready: true } | { ready: false; error: string };

declare global {
  // Defined by cmd/wasm once the Go program starts.
  var asteroidInspect: ((source: string) => string) | undefined;
}

const loaded = (async () => {
  const go = new Go();
  const { instance } = await WebAssembly.instantiateStreaming(fetch(wasmUrl), go.importObject);
  void go.run(instance); // resolves only when the Go program exits, which it doesn't
  if (!globalThis.asteroidInspect) throw new Error('the wasm module did not register asteroidInspect');
})();

loaded.then(
  () => postMessage({ ready: true } satisfies Ready),
  (e: unknown) => postMessage({ ready: false, error: String(e) } satisfies Ready),
);

addEventListener('message', async (event: MessageEvent<Request>) => {
  const { id, source } = event.data;
  try {
    await loaded;
    const started = performance.now();
    const json = globalThis.asteroidInspect!(source);
    const ms = performance.now() - started;
    const parsed = JSON.parse(json) as InspectResult | { error: string };
    if ('error' in parsed) throw new Error(parsed.error);
    postMessage({ id, ok: true, result: parsed, ms } satisfies Response);
  } catch (e) {
    postMessage({ id, ok: false, error: e instanceof Error ? e.message : String(e) } satisfies Response);
  }
});
