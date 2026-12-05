# Asteroid

An Interpreter for the Asteroid programming language. Written following the book "Writing An Interpreter In Go" by Thorsten Ball.

## Current Features

- [x] Simple Tokenizer (Lexer) - accepts multi-character operators and basic keywords.
- [x] REPL (Read-Eval-Print-Loop) - accepts single line input and prints the tokens generated.
- [x] Parser (in progress) - parses `let` and `return` statements; expressions are skipped up to the next semicolon for now.
- [x] Browser playground - the lexer and parser compiled to WebAssembly (see below).

## Try it in the browser

**[asteroid.rohankhatua.dev](https://asteroid.rohankhatua.dev)** runs Asteroid's lexer and parser in your browser. Type a program and watch it become a token stream and a syntax tree; hover a token or a tree node to highlight the source it came from. Example programs show what the parser handles so far and where it stops, and the Share button puts your program in the URL.

How it's built:

- [`inspect`](inspect/inspect.go) runs the lexer and parser over a program and returns the tokens, the tree and the parser errors as JSON-ready data. Tokens carry byte offsets (`Start`, `End`) so the page can map them back to the source.
- [`cmd/wasm`](cmd/wasm/main.go) compiles that to WebAssembly with the standard Go toolchain (`GOOS=js GOARCH=wasm`) and exposes one function, `asteroidInspect(source)`.
- [`playground/`](playground) is a Vite + React + TypeScript page with a CodeMirror 6 editor. The wasm runs in a Web Worker; if a run takes more than 2 seconds the worker is killed and restarted, so a hang can't freeze the tab.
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
| Go | 11 | 1021 | 127 | 104 | 790 |
| YAML | 2 | 138 | 21 | 15 | 102 |
| License | 1 | 21 | 4 | 0 | 17 |
| Markdown | 1 | 26 | 8 | 0 | 18 |
| gitignore | 1 | 2 | 0 | 0 | 2 |
| Total | 16 | 1208 | 160 | 119 | 929 |

<!---end--->
