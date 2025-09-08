package commands

import (
	"net"

	"github.com/bmqube/pigeon/subscription"
	"github.com/bmqube/pigeon/types"
)

type ConnectCommand struct {
}

func (cmd *ConnectCommand) Execute(conn net.Conn, message types.Message, sm *subscription.SubscriptionManager) {
	conn.Write([]byte("+OK\r\n"))
}

func (cmd *ConnectCommand) ValidateArgs(message types.Message) error {
	return nil
}
