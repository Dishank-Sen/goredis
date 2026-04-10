package main

import "fmt"

type Commander interface{
	Execute() Result
}

type ResultType int

const(
	StringResult ResultType = iota
	IntResult
	NilResult
	ErrorResult
	OkResult
)

type Result struct{
	Type ResultType
	Str string
	Int int
	Err error
}

type ArrayCommand struct{
	Array []string
	Store *Store
}

func NewArrayCommand(cmd []string, s *Store) *ArrayCommand{
	return &ArrayCommand{
		Array: cmd,
		Store: s,
	}
}

// SET key value
// GET key
// MSET key1 value1 key2 value2
// MGET key1 key2
// DEL key
// EXISTS key

func (a *ArrayCommand) Execute() Result{
	switch a.Array[0] {
	case "SET":
		return a.setHandler()
	case "GET":
		return a.getHandler()
	case "MSET":
		return a.msetHandler()
	case "DEL":
		return a.delHandler()
	case "EXISTS":
		return a.existsHandler()
	default:
		return a.defaultResult()
	}
}

func (a *ArrayCommand) defaultResult() Result{
	return Result{
		Type: ErrorResult,
		Err: fmt.Errorf("unknown command"),
	}
}

func (a *ArrayCommand) setHandler() Result{
	a.Store.mu.Lock()
	defer a.Store.mu.Unlock()
	// SET, key, value
	a.Store.Map[a.Array[1]] = a.Array[2]
	return Result{
		Type: OkResult,
	}
}

func (a *ArrayCommand) getHandler() Result{
	a.Store.mu.Lock()
	defer a.Store.mu.Unlock()
	// GET, key
	key, ok := a.Store.Map[a.Array[1]]
	if !ok{
		return Result{
			Type: NilResult,
		}
	}
	return Result{
		Type: StringResult,
		Str: key,
	}
}

func (a *ArrayCommand) msetHandler() Result{
	a.Store.mu.Lock()
	// MSET, key1, value1, key2, value2
	defer a.Store.mu.Unlock()
	for i := 1; i < len(a.Array); i += 2 {
		a.Store.Map[a.Array[i]] = a.Array[i+1]
	}
	return Result{
		Type: OkResult,
	}
}

func (a *ArrayCommand) delHandler() Result{
	return Result{}
}

func (a *ArrayCommand) existsHandler() Result{
	return Result{}
}