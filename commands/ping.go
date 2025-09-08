package commands

import (
	"errors"
	"net"

	"github.com/bmqube/pigeon/subscription"
	"github.com/bmqube/pigeon/types"
)

type PingCommand struct {
}

func (cmd *PingCommand) Execute(conn net.Conn, message types.Message, sm *subscription.SubscriptionManager) {
	conn.Write([]byte("PONG\r\n"))
}

func (cmd *PingCommand) ValidateArgs(message types.Message) error {
	if len(message.Args) > 0 || message.Payload != "" {
		return errors.New("Invalid argument")
	}

	return nil
}
