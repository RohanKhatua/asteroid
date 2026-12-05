// Syntax highlighting for Asteroid in CodeMirror. Mirrors lexer/lexer.go:
// identifiers are letters and underscores (no digits), numbers are integers,
// strings are double-quoted with no escapes.

import { HighlightStyle, StreamLanguage, syntaxHighlighting, type StreamParser } from '@codemirror/language';
import { tags as t } from '@lezer/highlight';

export const KEYWORDS = new Set(['fn', 'let', 'if', 'else', 'return']);
export const BOOLEANS = new Set(['true', 'false']);
const OPERATOR = /^(==|!=|[=+\-!*/<>])/;
const PUNCTUATION = /^[,;:(){}[\]]/;

/** The highlight class for the next token at the start of `text`, and its length. */
export function classify(text: string): { style: string | null; length: number } {
  const ws = /^[ \t\r\n]+/.exec(text);
  if (ws) return { style: null, length: ws[0].length };
  const word = /^[A-Za-z_]+/.exec(text);
  if (word) {
    const w = word[0];
    return { style: KEYWORDS.has(w) ? 'keyword' : BOOLEANS.has(w) ? 'bool' : 'variableName', length: w.length };
  }
  const str = /^"[^"]*"?/.exec(text);
  if (str) return { style: 'string', length: str[0].length };
  const num = /^[0-9]+/.exec(text);
  if (num) return { style: 'number', length: num[0].length };
  const op = OPERATOR.exec(text);
  if (op) return { style: 'operator', length: op[0].length };
  if (PUNCTUATION.test(text)) return { style: 'punctuation', length: 1 };
  return { style: 'invalid', length: Math.max(1, String.fromCodePoint(text.codePointAt(0) ?? 32).length) };
}

const parser: StreamParser<null> = {
  name: 'asteroid',
  startState: () => null,
  token(stream) {
    const { style, length } = classify(stream.string.slice(stream.pos));
    stream.pos += length;
    return style;
  },
};

export const asteroidLanguage = StreamLanguage.define(parser);

export const asteroidHighlight = syntaxHighlighting(
  HighlightStyle.define([
    { tag: t.keyword, color: 'var(--accent-ink)', fontWeight: '700' },
    { tag: t.bool, color: 'var(--accent-ink)' },
    { tag: t.number, color: 'var(--link)' },
    { tag: t.string, color: 'var(--string)' },
    { tag: t.operator, color: 'var(--ink)' },
    { tag: t.punctuation, color: 'var(--muted)' },
    { tag: t.variableName, color: 'var(--ink)' },
    { tag: t.invalid, color: 'var(--danger)', textDecoration: 'underline wavy' },
  ]),
);
