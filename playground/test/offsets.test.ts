import { describe, expect, it } from 'vitest';
import { byteToUtf16, lineCol } from '../src/lib/offsets';

describe('byteToUtf16', () => {
  it('is the identity for ASCII', () => {
    const map = byteToUtf16('let x = 5;');
    expect([0, 4, 10].map(map)).toEqual([0, 4, 10]);
  });

  it('maps multi-byte characters', () => {
    // é is 2 bytes / 1 unit, ✱ is 3 bytes / 1 unit, 😀 is 4 bytes / 2 units
    const s = 'é✱😀x';
    const map = byteToUtf16(s);
    expect(map(0)).toBe(0);
    expect(map(2)).toBe(1); // ✱
    expect(map(5)).toBe(2); // 😀
    expect(map(9)).toBe(4); // x
    expect(map(10)).toBe(5); // end
    expect(map(3)).toBe(1); // inside ✱ → its start
    expect(map(99)).toBe(5); // clamped
  });
});

describe('lineCol', () => {
  it('counts 1-based lines and columns', () => {
    const s = 'let a = 1;\n  let b = 2;';
    expect(lineCol(s, 0)).toEqual({ line: 1, col: 1 });
    expect(lineCol(s, 13)).toEqual({ line: 2, col: 3 });
  });
});
