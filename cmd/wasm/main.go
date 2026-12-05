//go:build js && wasm

// Command wasm exposes Asteroid's lexer and parser to JavaScript for the
// browser playground. Build it with:
//
//	GOOS=js GOARCH=wasm go build -o playground/public/asteroid.wasm ./cmd/wasm
//
// It defines one global function, asteroidInspect(source) → JSON string
// (see package inspect), then blocks so the function stays callable.
package main

import (
	"asteroid/inspect"
	"encoding/json"
	"syscall/js"
)

func main() {
	js.Global().Set("asteroidInspect", js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 || args[0].Type() != js.TypeString {
			return `{"error":"asteroidInspect expects one string argument"}`
		}
		b, err := json.Marshal(inspect.Inspect(args[0].String()))
		if err != nil {
			return `{"error":` + jsonString(err.Error()) + `}`
		}
		return string(b)
	}))
	select {}
}

func jsonString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
