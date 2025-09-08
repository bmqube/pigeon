package server

import (
	"bufio"
	"fmt"
	"net"

	"github.com/bmqube/pigeon/commands"
	"github.com/bmqube/pigeon/protocol"
)

type ConnectionHandler struct {
	s        *Server
	registry *commands.Registry
}

func NewConnectionHandler(s *Server) *ConnectionHandler {
	return &ConnectionHandler{
		registry: commands.NewRegistry(),
		s:        s,
	}
}

func (ch *ConnectionHandler) Handle(conn net.Conn) {
	err := ch.init(conn)

	if err != nil {
		panic(err)
	}

	defer conn.Close()

	for {
		if err := ch.processRequest(conn); err != nil {
			break
		}
	}
}

func (ch *ConnectionHandler) init(conn net.Conn) error {
	addrs, err := net.InterfaceAddrs()
	var hostIP string
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				hostIP = ipnet.IP.String()
			}
		}
	}

	if err != nil {
		return err
	}

	clientIP := conn.RemoteAddr().(*net.TCPAddr).IP.String()

	data := fmt.Sprintf(`INFO {"host": "%s", "port": "42069","client_ip": "%s"}`+"\r\n", hostIP, clientIP)

	conn.Write([]byte(data))

	return nil
}

func (ch *ConnectionHandler) processRequest(conn net.Conn) error {
	ch.s.Manager.Update(conn)

	reader := bufio.NewReader(conn)

	parsedData, err := protocol.Deserialize(reader)
	if err != nil {
		return err
	}

	command := ch.registry.Get(parsedData.Command)
	if command == nil {
		conn.Write([]byte("-ERR unknown command\r\n"))
		return nil
	}

	command.Execute(conn, *parsedData, ch.s.Subs)

	return nil
}
