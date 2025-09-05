package commands

import "net"

type ConnectCommand struct {
}

func (cmd *ConnectCommand) Excute(conn net.Conn) {
	conn.Write([]byte("+OK\r\n"))
}
