// Package object defines the values Asteroid programs evaluate to.
package object

import (
	"asteroid/ast"
	"hash/fnv"
	"strconv"
	"strings"
)

type ObjectType string

const (
	INTEGER_OBJ      = "INTEGER"
	BOOLEAN_OBJ      = "BOOLEAN"
	STRING_OBJ       = "STRING"
	NULL_OBJ         = "NULL"
	RETURN_VALUE_OBJ = "RETURN_VALUE"
	ERROR_OBJ        = "ERROR"
	FUNCTION_OBJ     = "FUNCTION"
	BUILTIN_OBJ      = "BUILTIN"
	ARRAY_OBJ        = "ARRAY"
	HASH_OBJ         = "HASH"
)

// Object is every value in Asteroid. Inspect prints it the way the REPL shows it.
type Object interface {
	Type() ObjectType
	Inspect() string
}

type Integer struct{ Value int64 }

func (i *Integer) Type() ObjectType { return INTEGER_OBJ }
func (i *Integer) Inspect() string  { return strconv.FormatInt(i.Value, 10) }

type Boolean struct{ Value bool }

func (b *Boolean) Type() ObjectType { return BOOLEAN_OBJ }
func (b *Boolean) Inspect() string  { return strconv.FormatBool(b.Value) }

type String struct{ Value string }

func (s *String) Type() ObjectType { return STRING_OBJ }
func (s *String) Inspect() string  { return s.Value }

type Null struct{}

func (n *Null) Type() ObjectType { return NULL_OBJ }
func (n *Null) Inspect() string  { return "null" }

// ReturnValue wraps the value of a return statement while it unwinds
// through enclosing blocks.
type ReturnValue struct{ Value Object }

func (rv *ReturnValue) Type() ObjectType { return RETURN_VALUE_OBJ }
func (rv *ReturnValue) Inspect() string  { return rv.Value.Inspect() }

// Error is a runtime error. Start and End are the byte span of the source
// that caused it.
type Error struct {
	Message string
	Start   int
	End     int
}

func (e *Error) Type() ObjectType { return ERROR_OBJ }
func (e *Error) Inspect() string  { return "ERROR: " + e.Message }

// Function is a function value: its parameters, body, and the environment
// it was defined in, which is what makes closures work.
type Function struct {
	Parameters []*ast.Identifier
	Body       *ast.BlockStatement
	Env        *Environment
}

func (f *Function) Type() ObjectType { return FUNCTION_OBJ }
func (f *Function) Inspect() string {
	params := make([]string, len(f.Parameters))
	for i, p := range f.Parameters {
		params[i] = p.String()
	}
	return "fn(" + strings.Join(params, ", ") + ") { " + f.Body.String() + " }"
}

// BuiltinFunction is a function written in Go. It gets the environment so
// builtins like puts can reach the program's output.
type BuiltinFunction func(env *Environment, args ...Object) Object

type Builtin struct {
	Name string
	Fn   BuiltinFunction
}

func (b *Builtin) Type() ObjectType { return BUILTIN_OBJ }
func (b *Builtin) Inspect() string  { return "builtin function " + b.Name }

type Array struct{ Elements []Object }

func (a *Array) Type() ObjectType { return ARRAY_OBJ }
func (a *Array) Inspect() string {
	parts := make([]string, len(a.Elements))
	for i, e := range a.Elements {
		parts[i] = nested(e)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// HashKey identifies a hashable value: two equal strings, integers or
// booleans have the same HashKey.
type HashKey struct {
	Type  ObjectType
	Value uint64
}

// Hashable is implemented by the values that can be hash keys.
type Hashable interface {
	Object
	HashKey() HashKey
}

func (i *Integer) HashKey() HashKey { return HashKey{Type: i.Type(), Value: uint64(i.Value)} }

func (b *Boolean) HashKey() HashKey {
	var v uint64
	if b.Value {
		v = 1
	}
	return HashKey{Type: b.Type(), Value: v}
}

func (s *String) HashKey() HashKey {
	h := fnv.New64a()
	h.Write([]byte(s.Value))
	return HashKey{Type: s.Type(), Value: h.Sum64()}
}

type HashPair struct {
	Key   Object
	Value Object
}

// Hash maps keys to values. Order records insertion order, so a hash
// prints the same way every time.
type Hash struct {
	Pairs map[HashKey]HashPair
	Order []HashKey
}

func NewHash() *Hash { return &Hash{Pairs: map[HashKey]HashPair{}} }

// Set adds or replaces a pair.
func (h *Hash) Set(key Hashable, value Object) {
	k := key.HashKey()
	if _, ok := h.Pairs[k]; !ok {
		h.Order = append(h.Order, k)
	}
	h.Pairs[k] = HashPair{Key: key, Value: value}
}

func (h *Hash) Type() ObjectType { return HASH_OBJ }
func (h *Hash) Inspect() string {
	parts := make([]string, 0, len(h.Order))
	for _, k := range h.Order {
		p := h.Pairs[k]
		parts = append(parts, nested(p.Key)+": "+nested(p.Value))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// nested prints a value inside an array or hash, quoting strings so
// ["a", "b"] doesn't print as [a, b].
func nested(o Object) string {
	if s, ok := o.(*String); ok {
		return strconv.Quote(s.Value)
	}
	return o.Inspect()
}
