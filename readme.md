# Asteroid

An Interpreter for the Asteroid programming language. Written following the book "Writing An Interpreter In Go" by Thorsten Ball.

## The language

Asteroid is a Monkey-style language: integers, booleans, strings, arrays, hashes, `if`/`else`, `let` bindings, first-class functions and closures, and the builtins `len`, `first`, `last`, `rest`, `push` and `puts`.

```
let map = fn(arr, f) {
  let iter = fn(arr, acc) {
    if (len(arr) == 0) { acc } else { iter(rest(arr), push(acc, f(first(arr)))) }
  };
  iter(arr, [])
};

let people = [{"name": "Ada"}, {"name": "Grace"}];
puts(map(people, fn(p) { "Hello, " + p["name"] }));
```

The interpreter has three stages:

- **Lexer** (`lexer/`): turns source into tokens, each with its byte span in the source.
- **Parser** (`parser/`): a Pratt (top-down operator precedence) parser that builds the syntax tree in `ast/`, with spans on every node, and reports errors with positions.
- **Evaluator** (`evaluator/`, `object/`): a tree-walking interpreter with environments for closures, runtime errors that point at the expression that caused them, and a call-depth limit, so runaway recursion becomes an error instead of a crash.

Run the REPL with `go run .`.

## Known Limitations

- Identifiers are letters and underscores only: `x1` lexes as `x` then `1`.
- Integers only, no floating point numbers. Strings have no escape sequences.
- No loops; iteration is recursion (up to 2000 calls deep).
- Only ASCII is understood outside strings.

## Try it in the browser

**[asteroid.rohankhatua.dev](https://asteroid.rohankhatua.dev)** runs the whole interpreter in your browser. Run a program and see every stage: its output and value, the token stream and the syntax tree. Hover a token, a tree node or an error to highlight the source it came from. Example programs cover closures, recursion, map/reduce and hashes, and the Share button puts your program in the URL.

How it's built:

- [`inspect`](inspect/inspect.go) runs the lexer, parser and evaluator over a program and returns the tokens, the tree, errors and the result (output and final value) as JSON-ready data, with byte spans so the page can map everything back to the source.
- [`cmd/wasm`](cmd/wasm/main.go) compiles that to WebAssembly with the standard Go toolchain (`GOOS=js GOARCH=wasm`) and exposes one function, `asteroidInspect(source, evaluate)`.
- [`playground/`](playground) is a Vite + React + TypeScript page with a CodeMirror 6 editor. The wasm runs in a Web Worker; if a program runs for more than 2 seconds the worker is killed and replaced, so an endless computation can't freeze the tab.
- It's deployed as static assets on Cloudflare Workers by [`.github/workflows/deploy.yml`](.github/workflows/deploy.yml) on every push to `main`.

To run it locally (needs Go and [Bun](https://bun.sh)):

```sh
cd playground
bun install
bun run dev        # builds the wasm, then starts Vite
bun run test       # unit tests, plus an end-to-end test against the real wasm
```

Go tests: `go test ./...` from the repository root.

## Known Limitations

- Only supports UTF-8 characters, no Unicode support yet.
- Only Integers are supported, no floating point numbers.

<!---start--->

| Language | Files | Lines | Blanks | Comments | Lines of Code |
|----------|-------|-------|---------|-----------|---------------|

<!---end--->
