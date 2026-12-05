package evaluator

import (
	"asteroid/object"
	"fmt"
)

// Errors from builtins carry no span; applyFunction points them at the call.
func builtinError(format string, a ...any) *object.Error {
	return &object.Error{Message: fmt.Sprintf(format, a...)}
}

func arity(name string, args []object.Object, want int) *object.Error {
	if len(args) != want {
		return builtinError("wrong number of arguments to `%s`: want=%d, got=%d", name, want, len(args))
	}
	return nil
}

// arrayArg checks that a builtin got exactly one argument, an array.
func arrayArg(name string, args []object.Object) (*object.Array, *object.Error) {
	if err := arity(name, args, 1); err != nil {
		return nil, err
	}
	arr, ok := args[0].(*object.Array)
	if !ok {
		return nil, builtinError("argument to `%s` must be ARRAY, got %s", name, args[0].Type())
	}
	return arr, nil
}

var builtins = map[string]*object.Builtin{
	"len": {Name: "len", Fn: func(_ *object.Environment, args ...object.Object) object.Object {
		if err := arity("len", args, 1); err != nil {
			return err
		}
		switch arg := args[0].(type) {
		case *object.String:
			return &object.Integer{Value: int64(len(arg.Value))}
		case *object.Array:
			return &object.Integer{Value: int64(len(arg.Elements))}
		default:
			return builtinError("argument to `len` not supported, got %s", args[0].Type())
		}
	}},
	"first": {Name: "first", Fn: func(_ *object.Environment, args ...object.Object) object.Object {
		arr, err := arrayArg("first", args)
		if err != nil {
			return err
		}
		if len(arr.Elements) > 0 {
			return arr.Elements[0]
		}
		return NULL
	}},
	"last": {Name: "last", Fn: func(_ *object.Environment, args ...object.Object) object.Object {
		arr, err := arrayArg("last", args)
		if err != nil {
			return err
		}
		if n := len(arr.Elements); n > 0 {
			return arr.Elements[n-1]
		}
		return NULL
	}},
	// rest returns a new array without the first element.
	"rest": {Name: "rest", Fn: func(_ *object.Environment, args ...object.Object) object.Object {
		arr, err := arrayArg("rest", args)
		if err != nil {
			return err
		}
		if n := len(arr.Elements); n > 0 {
			rest := make([]object.Object, n-1)
			copy(rest, arr.Elements[1:])
			return &object.Array{Elements: rest}
		}
		return NULL
	}},
	// push returns a new array with the element appended; arrays are immutable.
	"push": {Name: "push", Fn: func(_ *object.Environment, args ...object.Object) object.Object {
		if err := arity("push", args, 2); err != nil {
			return err
		}
		arr, ok := args[0].(*object.Array)
		if !ok {
			return builtinError("argument to `push` must be ARRAY, got %s", args[0].Type())
		}
		elements := make([]object.Object, len(arr.Elements), len(arr.Elements)+1)
		copy(elements, arr.Elements)
		return &object.Array{Elements: append(elements, args[1])}
	}},
	// puts prints each argument on its own line and returns null.
	"puts": {Name: "puts", Fn: func(env *object.Environment, args ...object.Object) object.Object {
		for _, arg := range args {
			fmt.Fprintln(env.Output(), arg.Inspect())
		}
		return NULL
	}},
}
