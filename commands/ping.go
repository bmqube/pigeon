package commands

import "net"

type PingCommand struct {
}

func (cmd *PingCommand) Excute(conn net.Conn) {
	conn.Write([]byte("PONG\r\n"))
}
