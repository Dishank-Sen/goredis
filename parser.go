package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Parser struct{
	Reader *bufio.Reader
	Store *Store
}

func NewParser(r *bufio.Reader, s *Store) *Parser{
	return &Parser{
		Reader: r,
		Store: s,
	}
}

func (p *Parser) Array() (Commander, error){
	line, err := p.Reader.ReadString('\n')
	if err != nil{
		return nil, err
	}
	n, err := strconv.Atoi(strings.TrimSpace(line[1:]))
	if err != nil{
		return nil, err
	}

	// $4\r\nMSET\r\n
	cmd := make([]string, n)
	for i := 0; i < n; i++ {
		line, err := p.Reader.ReadString('\n')
		if err != nil{
			return nil, err
		}
		length, err := strconv.Atoi(strings.TrimSpace(line[1:]))
		if err != nil{
			return nil, err
		}
		data := make([]byte, length)
		_, err = io.ReadFull(p.Reader, data)
		if err != nil{
			return nil, err
		}
		p.Reader.ReadString('\n') // discard "\r\n"
		cmd[i] = string(data)
	}
	fmt.Println(cmd)
	return NewArrayCommand(cmd, p.Store), nil
}