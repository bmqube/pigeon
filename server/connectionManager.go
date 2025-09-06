package server

import (
	"net"
	"sync"
	"time"
)

type Connection struct {
	Conn     net.Conn
	LastSeen time.Time
}

type ConnectionManager struct {
	mu    sync.RWMutex
	conns map[net.Conn]*Connection // subject → sid → sub
}

func NewConnectionManager() *ConnectionManager {
	return &ConnectionManager{
		conns: make(map[net.Conn]*Connection),
	}
}

func (cm *ConnectionManager) Update(conn net.Conn) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if _, exists := cm.conns[conn]; !exists {
		cm.conns[conn] = &Connection{
			Conn:     conn,
			LastSeen: time.Now(),
		}
	} else {
		cm.conns[conn].LastSeen = time.Now()
	}

}
