package types

import "net"

type Subscription struct {
	SID  int
	Conn net.Conn
}
