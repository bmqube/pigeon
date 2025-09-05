package main

import (
	"net"

	"github.com/bmqube/pigeon/utils"
)

type Server struct {
	Address string
	handler *utils.ConnectionHandler
}

func NewServer(address string) *Server {
	return &Server{
		Address: address,
		handler: utils.NewConnectionHandler(),
	}
}

func (s *Server) Start() {
	listener, err := net.Listen("tcp", s.Address)

	if err != nil {
		panic(err)
	}

	for {
		conn, err := listener.Accept()

		if err != nil {
			panic(err)
		}

		go s.handler.HandleConnection(conn)
	}
}

func main() {
	server := NewServer(":42069")
	server.Start()
}
