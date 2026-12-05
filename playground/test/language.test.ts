import { describe, expect, it } from 'vitest';
import { examples } from '../src/lib/examples';
import { classify } from '../src/lib/language';

function styles(text: string): [string, string | null][] {
  const out: [string, string | null][] = [];
  for (let i = 0; i < text.length; ) {
    const { style, length } = classify(text.slice(i));
    if (style) out.push([text.slice(i, i + length), style]);
    i += length;
  }
  return out;
}

describe('highlighter', () => {
  it('follows the lexer: keywords, identifiers, integers, operators', () => {
    expect(styles('let add = fn(x) { return x1 != true; }')).toEqual([
      ['let', 'keyword'],
      ['add', 'variableName'],
      ['=', 'operator'],
      ['fn', 'keyword'],
      ['(', 'punctuation'],
      ['x', 'variableName'],
      [')', 'punctuation'],
      ['{', 'punctuation'],
      ['return', 'keyword'],
      ['x', 'variableName'], // identifiers have no digits in Asteroid
      ['1', 'number'],
      ['!=', 'operator'],
      ['true', 'bool'],
      [';', 'punctuation'],
      ['}', 'punctuation'],
    ]);
  });

  it('highlights strings, brackets and colons', () => {
    expect(styles('{"a b": [1]}')).toEqual([
      ['{', 'punctuation'],
      ['"a b"', 'string'],
      [':', 'punctuation'],
      ['[', 'punctuation'],
      ['1', 'number'],
      [']', 'punctuation'],
      ['}', 'punctuation'],
    ]);
    expect(styles('"open')).toEqual([['"open', 'string']]);
  });

  it('marks characters the lexer rejects', () => {
    expect(styles('3.1 @')).toEqual([
      ['3', 'number'],
      ['.', 'invalid'],
      ['1', 'number'],
      ['@', 'invalid'],
    ]);
  });
});

describe('examples', () => {
  it('have unique ids and use only characters the lexer knows', () => {
    expect(new Set(examples.map((e) => e.id)).size).toBe(examples.length);
    for (const e of examples) {
      expect(styles(e.source).filter(([, s]) => s === 'invalid'), e.id).toEqual([]);
    }
  });
});
