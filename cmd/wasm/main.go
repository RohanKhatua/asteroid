//go:build js && wasm

// Command wasm exposes Asteroid's lexer, parser and evaluator to JavaScript for the
// browser playground. Build it with:
//
//	GOOS=js GOARCH=wasm go build -o playground/public/asteroid.wasm ./cmd/wasm
//
// It defines one global function, asteroidInspect(source, evaluate = true)
// → JSON string (see package inspect), then blocks so the function stays
// callable.
package main

import (
	"asteroid/inspect"
	"encoding/json"
	"fmt"
	"syscall/js"
)

func main() {
	js.Global().Set("asteroidInspect", js.FuncOf(func(_ js.Value, args []js.Value) (result any) {
		// An unrecovered panic would end the Go program and leave the page
		// with a dead interpreter; report it as an error instead.
		defer func() {
			if r := recover(); r != nil {
				result = `{"error":` + jsonString(fmt.Sprint("internal error: ", r)) + `}`
			}
		}()
		if len(args) < 1 || args[0].Type() != js.TypeString {
			return `{"error":"asteroidInspect expects a string argument"}`
		}
		var res inspect.Result
		if len(args) > 1 && args[1].Type() == js.TypeBoolean && !args[1].Bool() {
			res = inspect.Parse(args[0].String())
		} else {
			res = inspect.Inspect(args[0].String())
		}
		b, err := json.Marshal(res)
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
