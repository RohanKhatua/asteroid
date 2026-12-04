// Go's wasm_exec.js (copied from the Go toolchain by scripts/build-wasm.ts)
// defines globalThis.Go as a side effect.
import '../wasm/wasm_exec.js';

declare global {
  class Go {
    importObject: WebAssembly.Imports;
    run(instance: WebAssembly.Instance): Promise<void>;
  }
}
