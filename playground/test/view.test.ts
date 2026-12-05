import { describe, expect, it } from 'vitest';
import type { InspectResult } from '../src/lib/types';
import { categorize, tokenAt, toView } from '../src/lib/view';

// Shaped like the Go side's output for `let é = 5;` (é is ILLEGAL bytes).
const source = 'let x = "é";';
const result: InspectResult = {
  tokens: [
    { type: 'LET', literal: 'let', start: 0, end: 3 },
    { type: 'IDENT', literal: 'x', start: 4, end: 5 },
    { type: '=', literal: '=', start: 6, end: 7 },
    { type: 'ILLEGAL', literal: '"', start: 8, end: 9 },
    { type: 'ILLEGAL', literal: 'Ã', start: 9, end: 10 },
    { type: 'ILLEGAL', literal: '©', start: 10, end: 11 },
    { type: 'ILLEGAL', literal: '"', start: 11, end: 12 },
    { type: ';', literal: ';', start: 12, end: 13 },
    { type: 'EOF', literal: '', start: 13, end: 13 },
  ],
  program: {
    kind: 'Program',
    start: 0,
    end: 13,
    children: [
      {
        kind: 'LetStatement',
        role: undefined,
        value: 'x',
        start: 0,
        end: 13,
        children: [
          { kind: 'Identifier', value: 'x', start: 4, end: 5 },
          { kind: 'Unknown', role: 'value', start: 8, end: 12 },
        ],
      },
    ],
  },
  errors: [],
};

describe('toView', () => {
  const view = toView(source, result);

  it('converts byte offsets to editor offsets', () => {
    expect(view.tokens.at(-2)!.span).toEqual({ from: 11, to: 12 }); // ;
    expect(view.program.span).toEqual({ from: 0, to: 12 });
    expect(view.program.children[0]!.children[1]!.span).toEqual({ from: 8, to: 11 });
  });

  it('labels positions and counts', () => {
    expect(view.program.children[0]!.where).toBe('1:1–13');
    expect(view.statements).toBe(1);
    expect(view.marks).toHaveLength(4);
  });

  it('finds the token under the cursor', () => {
    expect(tokenAt(view.tokens, 4)).toBe(1);
    expect(tokenAt(view.tokens, 12)).toBe(7);
  });
});

describe('categorize', () => {
  it('groups token types', () => {
    expect(['LET', 'FUNCTION', 'IDENT', 'INT', '==', '{', 'ILLEGAL', 'EOF'].map(categorize)).toEqual([
      'keyword',
      'keyword',
      'ident',
      'int',
      'operator',
      'delimiter',
      'illegal',
      'eof',
    ]);
  });
});

describe('toView with an evaluation', () => {
  const src = 'puts(1);\n"é" + 1';
  const view = toView(src, {
    tokens: [{ type: 'EOF', literal: '', start: 17, end: 17 }],
    program: { kind: 'Program', start: 0, end: 17 },
    errors: [],
    eval: { output: '1\n', value: undefined, error: { message: 'type mismatch: STRING + INTEGER', start: 9, end: 17 } },
  });

  it('maps the runtime error span and marks it', () => {
    expect(view.eval?.output).toBe('1\n');
    expect(view.eval?.error?.span).toEqual({ from: 9, to: 16 });
    expect(view.eval?.error?.where).toBe('2:1–8');
    expect(view.marks).toEqual([{ from: 9, to: 16 }]);
  });
});
