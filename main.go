package main

import (
	"log"
	"net"
	"strings"
)

const defaultListenerAddr = ":3333"

type Config struct{
	Addr string
}

type Server struct{
	Cfg Config
	Ln net.Listener
}

func NewServer(cfg Config) *Server{
	if strings.TrimSpace(cfg.Addr) == ""{
		cfg.Addr = defaultListenerAddr
	} 
	return &Server{
		Cfg: cfg,
	}
}

func (s *Server) Start() error{
	ln, err := net.Listen("tcp", s.Cfg.Addr)
	if err != nil{
		return err
	}

	s.Ln = ln
	log.Println("server listeing on ", s.Cfg.Addr)
	return s.acceptLoop()
}

func (s *Server) acceptLoop() error{
	for{
		conn, err := s.Ln.Accept()
		if err != nil{
			log.Printf("error while listening: %v", err)
			continue
		}
		go s.handleConn(conn)
	}
}

func (s *Server) handleConn(conn net.Conn){
	log.Println("new connection")
	peer := NewPeer(conn)
	if err := peer.handle(); err != nil{
		log.Println("error in handleConn: ", err)
	}
}

func main(){
	server := NewServer(Config{Addr: ":5000"})
	if err := server.Start(); err != nil{
		log.Printf("error in server start: %v", err)
	}
}