// End to end: load the real asteroid.wasm (built by `bun run wasm`) the way the
// worker does, and check its output against the shapes the UI expects.
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { beforeAll, describe, expect, it } from 'vitest';
import { examples } from '../src/lib/examples';
import type { InspectResult } from '../src/lib/types';
import { toView } from '../src/lib/view';

const wasmDir = fileURLToPath(new URL('../src/wasm/', import.meta.url));
let inspect: (source: string, evaluate?: boolean) => InspectResult;

beforeAll(async () => {
  await import('../src/worker/wasm_exec-shim');
  const go = new Go();
  const { instance } = await WebAssembly.instantiate(readFileSync(wasmDir + 'asteroid.wasm'), go.importObject);
  void go.run(instance);
  inspect = (source, evaluate = true) => JSON.parse(globalThis.asteroidInspect!(source, evaluate)) as InspectResult;
});

// What each example prints and evaluates to. The runaway one is only parsed.
const expected: Record<string, { output: string; value?: string; error?: string }> = {
  'map-reduce': { output: '[1, 4, 9, 16, 25]\n', value: '55' },
  closures: { output: '15\n0\n', value: '3' },
  fibonacci: { output: '[0, 1, 1, 2, 3, 5, 8, 13, 21, 34, 55, 89, 144, 233, 377]\n', value: '6765' },
  hashes: { output: 'Ada knew Analytical Engine\nGrace knew COBOL\nGrace\n', value: '7' },
  errors: { output: 'Hello, Asteroid\n', error: 'type mismatch: INTEGER + NULL' },
};

describe('asteroid.wasm', () => {
  it('lexes, parses and evaluates', () => {
    const r = inspect('let x = 5; puts(x * 2); x + 1');
    expect(r.tokens.map((t) => t.type).slice(0, 5)).toEqual(['LET', 'IDENT', '=', 'INT', ';']);
    expect(r.program.children?.map((c) => c.kind)).toEqual(['LetStatement', 'ExpressionStatement', 'ExpressionStatement']);
    expect(r.errors).toEqual([]);
    expect(r.eval).toEqual({ output: '10\n', value: '6', type: 'INTEGER' });
  });

  it('reports parse errors with spans and skips evaluation', () => {
    const r = inspect('let = 1;');
    expect(r.errors).toEqual([{ message: "Expected next token to be 'IDENT' got '=' instead", start: 4, end: 5 }]);
    expect(r.eval).toBeUndefined();
  });

  it('parses without evaluating when asked', () => {
    expect(inspect('puts(1)', false).eval).toBeUndefined();
  });

  for (const e of examples) {
    it(`runs the "${e.title}" example`, () => {
      const r = inspect(e.source, e.id in expected);
      expect(r.errors, e.id).toEqual([]);
      const view = toView(e.source, r);
      for (const t of view.tokens) {
        if (t.category === 'string') expect(e.source.slice(t.span.from, t.span.to)).toBe(`"${t.literal}"`);
        else if (t.category !== 'eof') expect(e.source.slice(t.span.from, t.span.to), e.id).toBe(t.literal);
      }
      const want = expected[e.id];
      if (!want) return;
      expect(r.eval?.output, e.id).toBe(want.output);
      if (want.error) expect(r.eval?.error?.message, e.id).toBe(want.error);
      else expect(r.eval?.value, e.id).toBe(want.value);
    });
  }

  it('turns runaway recursion into an error instead of crashing', () => {
    const r = inspect('let f = fn(n) { f(n + 1) }; f(0)');
    expect(r.eval?.error?.message).toMatch(/maximum call depth/);
    // and the runtime is still alive afterwards
    expect(inspect('1 + 1').eval?.value).toBe('2');
  });

  it('keeps UTF-16 spans right after non-ASCII characters', () => {
    const src = '"é"; let y = 2;';
    const view = toView(src, inspect(src));
    const let_ = view.program.children.find((c) => c.kind === 'LetStatement')!;
    expect(src.slice(let_.span.from, let_.span.to)).toBe('let y = 2;');
  });
});
