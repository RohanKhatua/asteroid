// Turns the interpreter's byte-offset output into editor spans and labels.

import { byteToUtf16, lineCol } from './offsets';
import type { AstNode, InspectResult, Problem, Span, Token } from './types';

export type TokenCategory = 'keyword' | 'ident' | 'int' | 'string' | 'operator' | 'delimiter' | 'illegal' | 'eof';

const KEYWORD_TYPES = new Set(['FUNCTION', 'LET', 'TRUE', 'FALSE', 'IF', 'ELSE', 'RETURN']);
const DELIMITERS = new Set([',', ';', ':', '(', ')', '{', '}', '[', ']']);

export function categorize(type: string): TokenCategory {
  if (KEYWORD_TYPES.has(type)) return 'keyword';
  if (type === 'IDENT') return 'ident';
  if (type === 'INT') return 'int';
  if (type === 'STRING') return 'string';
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
  kind: string;
  value?: string;
  role?: string;
  span: Span;
  where: string;
  children: NodeView[];
}

export interface ProblemView {
  message: string;
  span: Span;
  where: string;
}

export interface EvalView {
  output: string;
  truncated: boolean;
  value?: string;
  type?: string;
  error?: ProblemView;
}

export interface ResultView {
  tokens: TokenView[];
  program: NodeView;
  errors: ProblemView[];
  eval?: EvalView;
  /** Set when the run hit the time limit: eval is absent, tokens and tree are from a parse-only pass. */
  timedOut?: boolean;
  statements: number;
  /** Spans to mark red in the editor: illegal characters, parse and runtime errors. */
  marks: Span[];
}

function where(source: string, span: Span): string {
  const a = lineCol(source, span.from);
  const b = lineCol(source, span.to);
  return a.line === b.line ? `${a.line}:${a.col}–${b.col}` : `${a.line}:${a.col}–${b.line}:${b.col}`;
}

export function toView(source: string, result: InspectResult): ResultView {
  const map = byteToUtf16(source);
  const toSpan = (start: number, end: number): Span => ({ from: map(start), to: map(end) });
  const problem = (p: Problem): ProblemView => {
    const span = toSpan(p.start, p.end);
    return { message: p.message, span, where: where(source, span) };
  };

  const tokens = result.tokens.map((t): TokenView => {
    const span = toSpan(t.start, t.end);
    const { line, col } = lineCol(source, span.from);
    return { ...t, span, line, col, category: categorize(t.type) };
  });
  const node = (n: AstNode): NodeView => {
    const span = toSpan(n.start, n.end);
    return {
      kind: n.kind,
      value: n.value,
      role: n.role,
      span,
      where: where(source, span),
      children: (n.children ?? []).map(node),
    };
  };
  const program = node(result.program);
  const errors = result.errors.map(problem);
  const ev = result.eval;
  const evalView: EvalView | undefined = ev && {
    output: ev.output,
    truncated: ev.truncated ?? false,
    value: ev.value,
    type: ev.type,
    error: ev.error && problem(ev.error),
  };

  return {
    tokens,
    program,
    errors,
    eval: evalView,
    statements: program.children.length,
    marks: [
      ...tokens.filter((t) => t.category === 'illegal').map((t) => t.span),
      ...errors.map((e) => e.span),
      ...(evalView?.error ? [evalView.error.span] : []),
    ],
  };
}

/** The token whose span contains (or ends at) a cursor offset, if any. */
export function tokenAt(tokens: TokenView[], offset: number): number {
  return tokens.findIndex((t) => t.category !== 'eof' && t.span.from <= offset && offset <= t.span.to);
}
