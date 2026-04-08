package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
)

type Peer struct{
	Conn net.Conn
	Reader *bufio.Reader
	Parser *Parser
	Store *Store
	Writer *Writer
}

func NewPeer(conn net.Conn) *Peer {
    reader := bufio.NewReader(conn)

    return &Peer{
        Conn:   conn,
        Reader: reader,
        Parser: NewParser(reader),
		Store: NewStore(),
		Writer: NewWriter(conn),
    }
}

// This function handles all request reading, parsing and executing command
// This is a blocking code
func (p *Peer) handle() error{
	for{
		b, err := p.Reader.Peek(1)
		if err != nil {
			if err == io.EOF {
				fmt.Println("client disconnected")
				return nil
			}
			return err
		}
		switch b[0] {
		case ArraysType:
			cmd, err := p.Parser.Array()
			if err != nil{
				return err
			}
			result := cmd.Execute(p.Store)
			if err := p.Writer.write(result); err != nil{
				return err
			}
		default:
			fmt.Println("unknown")
			line, _ := p.Reader.ReadString('\n')
			fmt.Println(line)
		}
	}
}