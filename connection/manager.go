package connection

import (
	"net"
	"sync"
	"time"

	"github.com/bmqube/pigeon/types"
)

type ConnectionManager struct {
	mu    sync.RWMutex
	conns map[net.Conn]*types.Connection // subject → sid → sub
}

func NewConnectionManager() *ConnectionManager {
	return &ConnectionManager{
		conns: make(map[net.Conn]*types.Connection),
	}
}

func (cm *ConnectionManager) Update(conn net.Conn) {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if _, exists := cm.conns[conn]; !exists {
		cm.conns[conn] = &types.Connection{
			Conn:     conn,
			LastSeen: time.Now(),
		}
	} else {
		cm.conns[conn].LastSeen = time.Now()
	}

}
