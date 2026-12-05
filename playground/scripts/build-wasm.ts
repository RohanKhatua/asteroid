// Compiles the interpreter's lexer and parser (../cmd/wasm) to WebAssembly and
// copies the matching wasm_exec.js glue from the Go toolchain next to it.
// Both outputs are gitignored; dev, build and typecheck run this first.
import { $ } from 'bun';
import { copyFileSync, existsSync, mkdirSync, statSync } from 'node:fs';
import { join, resolve } from 'node:path';

const root = resolve(import.meta.dir, '..', '..');
const out = resolve(import.meta.dir, '..', 'src', 'wasm');
mkdirSync(out, { recursive: true });

await $`go build -trimpath -ldflags=-s\ -w -o ${join(out, 'asteroid.wasm')} ./cmd/wasm`
  .cwd(root)
  .env({ ...process.env, GOOS: 'js', GOARCH: 'wasm' });

// wasm_exec.js moved from misc/wasm to lib/wasm in Go 1.24.
const goroot = (await $`go env GOROOT`.cwd(root).text()).trim();
const glue = ['lib/wasm/wasm_exec.js', 'misc/wasm/wasm_exec.js']
  .map((p) => join(goroot, p))
  .find((p) => existsSync(p));
if (!glue) throw new Error(`wasm_exec.js not found under ${goroot}`);
copyFileSync(glue, join(out, 'wasm_exec.js'));

const kb = (statSync(join(out, 'asteroid.wasm')).size / 1024).toFixed(0);
console.log(`asteroid.wasm: ${kb} KiB (${(await $`go version`.text()).trim()})`);
