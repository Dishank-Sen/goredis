package main

import (
	"fmt"
	"net"
)

// $<length>\r\n<data>\r\n   ----> for strings with spaces and newline
// +<data>\r\n  ---->  for simple string like OK,PONG

type Writer struct{
	Conn net.Conn
}

func NewWriter(conn net.Conn) *Writer{
	return &Writer{
		Conn: conn,
	}
}

func (w *Writer) write(r Result) error{
	switch r.Type {
	case StringResult:
		resp := fmt.Sprintf("$%d\r\n%s\r\n", len(r.Str), r.Str)
		w.Conn.Write([]byte(resp))

	case ErrorResult:
		// !<length>\r\n<error>\r\n
		resp := fmt.Sprintf("!%d\r\n%s\r\n", len(r.Err.Error()), r.Err.Error())
		w.Conn.Write([]byte(resp))
	
	case NilResult:
		w.Conn.Write([]byte("_\r\n"))
		
	case OkResult:
		w.Conn.Write([]byte("+OK\r\n"))

	default:
		w.Conn.Write([]byte("-ERR unknown\r\n"))
	}
	return nil
}