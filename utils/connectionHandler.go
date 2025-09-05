package utils

import (
	"fmt"
	"net"

	"github.com/bmqube/pigeon/commands"
)

type ConnectionHandler struct {
	registry *commands.Registry
}

func NewConnectionHandler() *ConnectionHandler {
	return &ConnectionHandler{
		registry: commands.NewRegistry(),
	}
}

func (ch *ConnectionHandler) HandleConnection(conn net.Conn) {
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

	clinetIP := conn.RemoteAddr().(*net.TCPAddr).IP.String()

	data := fmt.Sprintf(`INFO {"host": "%s", "port": "42069","client_ip": "%s"}`+"\r\n", hostIP, clinetIP)

	conn.Write([]byte(data))

	return nil
}

func (ch *ConnectionHandler) processRequest(conn net.Conn) error {
	data := make([]byte, 1024)
	_, err := conn.Read(data)

	if err != nil {
		return err
	}

	parsedData, err := Deserialize(data)

	if err != nil {
		return err
	}

	command := ch.registry.Get(parsedData.command)
	command.Excute(conn)

	return nil
}
