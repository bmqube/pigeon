package server

import (
	"net"
	"sync"
)

type Subscription struct {
	SID  int
	Conn net.Conn
}

type SubscriptionManager struct {
	mu    sync.RWMutex
	subs  map[string]map[net.Conn]map[int]*Subscription
	index map[net.Conn]map[int]string
}

func NewSubscriptionManager() *SubscriptionManager {
	return &SubscriptionManager{
		subs:  make(map[string]map[net.Conn]map[int]*Subscription),
		index: make(map[net.Conn]map[int]string),
	}
}

func (sm *SubscriptionManager) Subscribe(subject string, conn net.Conn, sid int) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	sub := &Subscription{
		SID:  sid,
		Conn: conn,
	}

	if sm.subs[subject] == nil {
		sm.subs[subject] = make(map[net.Conn]map[int]*Subscription)
	}

	if sm.subs[subject][conn] == nil {
		sm.subs[subject][conn] = make(map[int]*Subscription)
	}

	if sm.index[conn] == nil {
		sm.index[conn] = make(map[int]string)
	}

	sm.subs[subject][conn][sid] = sub
	sm.index[conn][sid] = subject
}

func (sm *SubscriptionManager) GetSubscriptions(subject string) []*Subscription {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	conns := sm.subs[subject]
	result := make([]*Subscription, 0)
	for _, sids := range conns {
		for _, sub := range sids {
			result = append(result, sub)
		}
	}

	return result
}

func (sm *SubscriptionManager) Unsubscribe(conn net.Conn, sid int) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	subject, ok := sm.index[conn][sid]

	if !ok {
		return
	}

	delete(sm.subs[subject][conn], sid)

	if len(sm.subs[subject][conn]) == 0 {
		delete(sm.subs[subject], conn)
	}

	if len(sm.subs[subject]) == 0 {
		delete(sm.subs, subject)
	}

	delete(sm.index[conn], sid)
	if len(sm.index[conn]) == 0 {
		delete(sm.index, conn)
	}
}
