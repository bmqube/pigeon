package commands

import (
	"errors"
	"net"

	"github.com/bmqube/pigeon/subscription"
	"github.com/bmqube/pigeon/types"
)

type PongCommand struct {
}

func (cmd *PongCommand) Execute(conn net.Conn, message types.Message, sm *subscription.SubscriptionManager) {
	conn.Write([]byte("PING\r\n"))
}

func (cmd *PongCommand) ValidateArgs(message types.Message) error {
	if len(message.Args) > 0 || message.Payload != "" {
		return errors.New("Invalid argument")
	}

	return nil
}
