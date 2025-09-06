package types

import (
	"net"
	"time"
)

type Connection struct {
	Conn     net.Conn
	LastSeen time.Time
}
