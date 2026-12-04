import { defineConfig } from 'vitest/config';

// Tests cover the pure modules (share links, offsets, highlighting, examples).
export default defineConfig({
  test: { include: ['test/**/*.test.ts'] },
});
