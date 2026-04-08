package main

import "fmt"

type Commander interface{
	Execute(s *Store) Result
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
}

func NewArrayCommand(cmd []string) *ArrayCommand{
	return &ArrayCommand{
		Array: cmd,
	}
}

// SET key value
// GET key
// MSET key1 value1 key2 value2
// MGET key1 key2
// DEL key
// EXISTS key

func (a *ArrayCommand) Execute(s *Store) Result{
	switch a.Array[0] {
	case "SET":
		return a.setHandler(s)
	case "GET":
		return a.getHandler(s)
	case "MSET":
		return a.msetHandler(s)
	case "DEL":
		return a.delHandler(s)
	case "EXISTS":
		return a.existsHandler(s)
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

func (a *ArrayCommand) setHandler(s *Store) Result{
	// SET, key, value
	s.Map[a.Array[1]] = a.Array[2]
	return Result{
		Type: OkResult,
	}
}

func (a *ArrayCommand) getHandler(s *Store) Result{
	// GET, key
	key, ok := s.Map[a.Array[1]]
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

func (a *ArrayCommand) msetHandler(s *Store) Result{
	return Result{}
}

func (a *ArrayCommand) delHandler(s *Store) Result{
	return Result{}
}

func (a *ArrayCommand) existsHandler(s *Store) Result{
	return Result{}
}