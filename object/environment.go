package object

import (
	"io"
	"os"
)

// MaxCallDepth bounds recursion, so a runaway recursive function becomes an
// Asteroid error instead of exhausting the Go stack.
const MaxCallDepth = 2000

// Environment maps names to values. Function calls get an environment
// enclosed by the one the function was defined in.
type Environment struct {
	store map[string]Object
	outer *Environment
	run   *run
}

// run is state shared by every environment of one evaluation.
type run struct {
	out   io.Writer
	depth int
}

// NewEnvironment returns a top-level environment that writes output to os.Stdout.
func NewEnvironment() *Environment {
	return &Environment{store: map[string]Object{}, run: &run{out: os.Stdout}}
}

func NewEnclosedEnvironment(outer *Environment) *Environment {
	return &Environment{store: map[string]Object{}, outer: outer, run: outer.run}
}

func (e *Environment) Get(name string) (Object, bool) {
	obj, ok := e.store[name]
	if !ok && e.outer != nil {
		obj, ok = e.outer.Get(name)
	}
	return obj, ok
}

func (e *Environment) Set(name string, val Object) Object {
	e.store[name] = val
	return val
}

// Output is where puts writes.
func (e *Environment) Output() io.Writer { return e.run.out }

// SetOutput changes where puts writes, for this environment and every
// environment enclosed by it.
func (e *Environment) SetOutput(w io.Writer) { e.run.out = w }

// Enter records a function call; it reports false if the call would exceed
// MaxCallDepth. Every successful Enter must be matched by Leave.
func (e *Environment) Enter() bool {
	if e.run.depth >= MaxCallDepth {
		return false
	}
	e.run.depth++
	return true
}

func (e *Environment) Leave() { e.run.depth-- }
