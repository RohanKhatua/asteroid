// Turns the interpreter's byte-offset output into editor spans and labels.

import { byteToUtf16, lineCol } from './offsets';
import type { AstNode, InspectResult, Span, Token } from './types';

export type TokenCategory = 'keyword' | 'ident' | 'int' | 'operator' | 'delimiter' | 'illegal' | 'eof';

const KEYWORD_TYPES = new Set(['FUNCTION', 'LET', 'TRUE', 'FALSE', 'IF', 'ELSE', 'RETURN']);
const DELIMITERS = new Set([',', ';', '(', ')', '{', '}']);

export function categorize(type: string): TokenCategory {
  if (KEYWORD_TYPES.has(type)) return 'keyword';
  if (type === 'IDENT') return 'ident';
  if (type === 'INT') return 'int';
  if (type === 'ILLEGAL') return 'illegal';
  if (type === 'EOF') return 'eof';
  if (DELIMITERS.has(type)) return 'delimiter';
  return 'operator';
}

export interface TokenView extends Token {
  span: Span;
  line: number;
  col: number;
  category: TokenCategory;
}

export interface NodeView {
  kind: AstNode['kind'];
  value?: string;
  note?: string;
  span: Span;
  where: string;
  children: NodeView[];
}

export interface ResultView {
  tokens: TokenView[];
  program: NodeView;
  errors: string[];
  statements: number;
  skipped: number;
  illegal: Span[];
}

function where(source: string, span: Span): string {
  const a = lineCol(source, span.from);
  const b = lineCol(source, span.to);
  return a.line === b.line ? `${a.line}:${a.col}–${b.col}` : `${a.line}:${a.col}–${b.line}:${b.col}`;
}

export function toView(source: string, result: InspectResult): ResultView {
  const map = byteToUtf16(source);
  const tokens = result.tokens.map((t): TokenView => {
    const span = { from: map(t.start), to: map(t.end) };
    const { line, col } = lineCol(source, span.from);
    return { ...t, span, line, col, category: categorize(t.type) };
  });
  const node = (n: AstNode): NodeView => {
    const span = { from: map(n.start), to: map(n.end) };
    return {
      kind: n.kind,
      value: n.value,
      note: n.note,
      span,
      where: where(source, span),
      children: (n.children ?? []).map(node),
    };
  };
  const program = node(result.program);
  return {
    tokens,
    program,
    errors: result.errors,
    statements: program.children.filter((c) => c.kind !== 'Skipped').length,
    skipped: program.children.filter((c) => c.kind === 'Skipped').length,
    illegal: tokens.filter((t) => t.category === 'illegal').map((t) => t.span),
  };
}

/** The token whose span contains (or ends at) a cursor offset, if any. */
export function tokenAt(tokens: TokenView[], offset: number): number {
  return tokens.findIndex((t) => t.category !== 'eof' && t.span.from <= offset && offset <= t.span.to);
}
