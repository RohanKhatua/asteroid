// What cmd/wasm returns (see package inspect in the Go module). Offsets are
// UTF-8 byte offsets into the source.

export interface Token {
  type: string;
  literal: string;
  start: number;
  end: number;
}

export interface AstNode {
  kind: string;
  value?: string;
  /** What the node is to its parent: condition, body, argument… */
  role?: string;
  start: number;
  end: number;
  children?: AstNode[];
}

export interface Problem {
  message: string;
  start: number;
  end: number;
}

export interface Evaluation {
  /** Everything the program printed with puts. */
  output: string;
  truncated?: boolean;
  /** The final value, as the REPL prints it; absent if the program has none. */
  value?: string;
  type?: string;
  error?: Problem;
}

export interface InspectResult {
  tokens: Token[];
  program: AstNode;
  /** Parse errors. When there are any, the program isn't evaluated. */
  errors: Problem[];
  eval?: Evaluation;
}

/** A source span in editor (UTF-16) offsets. */
export interface Span {
  from: number;
  to: number;
}
