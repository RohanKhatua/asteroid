import { describe, expect, it } from 'vitest';
import { decodeHash, encodeHash } from '../src/lib/share';

describe('share links', () => {
  it('round-trips a program through the URL hash', async () => {
    const source = 'let add = fn(x, y) { x + y; };\nlet π = "ünïcode ✱";\n';
    const hash = await encodeHash(source);
    expect(hash).toMatch(/^#code=[A-Za-z0-9_-]+$/);
    expect(await decodeHash(hash)).toBe(source);
  });

  it('compresses repetitive programs', async () => {
    const source = 'let x = 1;\n'.repeat(200);
    expect((await encodeHash(source)).length).toBeLessThan(source.length / 10);
  });

  it('returns null for hashes without a program or with garbage', async () => {
    expect(await decodeHash('')).toBeNull();
    expect(await decodeHash('#other=1')).toBeNull();
    expect(await decodeHash('#code=not-deflate')).toBeNull();
  });
});
