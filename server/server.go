package server

import (
	"fmt"
	"net"

	"github.com/bmqube/pigeon/connection"
	"github.com/bmqube/pigeon/subscription"
)

type Server struct {
	Address string
	handler *ConnectionHandler
	Subs    *subscription.SubscriptionManager
	Manager *connection.ConnectionManager
}

func NewServer(address string) *Server {
	s := &Server{
		Address: address,
		Subs:    subscription.NewSubscriptionManager(),
		Manager: connection.NewConnectionManager(),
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
