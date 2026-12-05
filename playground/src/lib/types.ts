// What cmd/wasm returns (see package inspect in the Go module). Offsets are
// UTF-8 byte offsets into the source.

export interface Token {
  type: string;
  literal: string;
  start: number;
  end: number;
}

export type NodeKind = 'Program' | 'LetStatement' | 'ReturnStatement' | 'Identifier' | 'Expression' | 'Skipped';

export interface AstNode {
  kind: NodeKind;
  value?: string;
  note?: string;
  start: number;
  end: number;
  children?: AstNode[];
}

export interface InspectResult {
  tokens: Token[];
  program: AstNode;
  errors: string[];
}

/** A source span in editor (UTF-16) offsets. */
export interface Span {
  from: number;
  to: number;
}
