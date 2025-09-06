package server

import (
	"fmt"
	"net"
)

type Server struct {
	Address string
	handler *ConnectionHandler
	Subs    *SubscriptionManager
	Manager *ConnectionManager
}

func NewServer(address string) *Server {
	s := &Server{
		Address: address,
		Subs:    NewSubscriptionManager(),
	}

	s.handler = NewConnectionHandler(s)

	return s
}

func (s *Server) Start() {
	listener, err := net.Listen("tcp", s.Address)

	if err != nil {
		panic(err)
	}

	fmt.Println("Listening for client connections on 0.0.0.0:" + s.Address)

	for {
		conn, err := listener.Accept()

		if err != nil {
			panic(err)
		}

		go s.handler.Handle(conn)
	}
}
