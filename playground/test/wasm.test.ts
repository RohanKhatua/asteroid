// End to end: load the real asteroid.wasm (built by `bun run wasm`) the way the
// worker does, and check its output against the shapes the UI expects.
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { beforeAll, describe, expect, it } from 'vitest';
import type { InspectResult } from '../src/lib/types';
import { toView } from '../src/lib/view';
import { examples } from '../src/lib/examples';

const wasmDir = fileURLToPath(new URL('../src/wasm/', import.meta.url));
let inspect: (source: string) => InspectResult;

beforeAll(async () => {
  await import('../src/worker/wasm_exec-shim');
  const go = new Go();
  const { instance } = await WebAssembly.instantiate(readFileSync(wasmDir + 'asteroid.wasm'), go.importObject);
  void go.run(instance);
  inspect = (source) => JSON.parse(globalThis.asteroidInspect!(source)) as InspectResult;
});

describe('asteroid.wasm', () => {
  it('lexes and parses a let statement', () => {
    const r = inspect('let x = 5;');
    expect(r.tokens.map((t) => t.type)).toEqual(['LET', 'IDENT', '=', 'INT', ';', 'EOF']);
    expect(r.program.children?.map((c) => c.kind)).toEqual(['LetStatement']);
    expect(r.errors).toEqual([]);
  });

  it('reports parser errors', () => {
    expect(inspect('let = 1;').errors).toEqual(["Expected next token to be 'IDENT' got '=' instead"]);
  });

  it('handles every example, with spans that fit the source', () => {
    for (const e of examples) {
      const view = toView(e.source, inspect(e.source));
      for (const t of view.tokens) {
        if (t.category !== 'eof') expect(e.source.slice(t.span.from, t.span.to), e.id).toBe(t.literal);
      }
      for (const n of view.program.children) {
        expect(n.span.to, e.id).toBeLessThanOrEqual(e.source.length);
      }
    }
  });

  it('keeps UTF-16 spans right after non-ASCII characters', () => {
    const src = '"é" let y = 2;';
    const view = toView(src, inspect(src));
    const let_ = view.program.children.find((c) => c.kind === 'LetStatement')!;
    expect(src.slice(let_.span.from, let_.span.to)).toBe('let y = 2;');
  });
});
