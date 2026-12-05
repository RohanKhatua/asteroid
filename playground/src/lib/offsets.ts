// The Go lexer counts UTF-8 bytes; the editor and JS strings count UTF-16 code
// units. These helpers translate between the two.

/** Returns a function mapping a UTF-8 byte offset in `source` to a UTF-16 offset. */
export function byteToUtf16(source: string): (byte: number) => number {
  const table: number[] = [];
  let utf16 = 0;
  for (const ch of source) {
    const cp = ch.codePointAt(0)!;
    const bytes = cp < 0x80 ? 1 : cp < 0x800 ? 2 : cp < 0x10000 ? 3 : 4;
    // a byte offset inside a multi-byte character maps to the character's start
    for (let i = 0; i < bytes; i++) table.push(utf16);
    utf16 += ch.length;
  }
  table.push(utf16);
  return (byte) => table[Math.max(0, Math.min(byte, table.length - 1))]!;
}

/** 1-based line and column of a UTF-16 offset. */
export function lineCol(source: string, offset: number): { line: number; col: number } {
  let line = 1;
  let lineStart = 0;
  for (let i = 0; i < offset && i < source.length; i++) {
    if (source.charCodeAt(i) === 10) {
      line++;
      lineStart = i + 1;
    }
  }
  return { line, col: offset - lineStart + 1 };
}
