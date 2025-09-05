package commands

import "net"

type Command interface {
	Excute(conn net.Conn)
}
