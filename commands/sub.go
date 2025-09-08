package commands

import (
	"errors"
	"net"
	"strconv"

	"github.com/bmqube/pigeon/subscription"
	"github.com/bmqube/pigeon/types"
)

type SubCommand struct {
}

func (cmd *SubCommand) Execute(conn net.Conn, message types.Message, sm *subscription.SubscriptionManager) {
	if err := cmd.ValidateArgs(message); err != nil {
		conn.Write([]byte(err.Error()))

		return
	}

	subject := message.Args[0]
	sid, err := strconv.Atoi(message.Args[1])

	if err != nil {
		conn.Write([]byte(err.Error()))
		return
	}

	sm.Subscribe(subject, conn, sid)

	conn.Write([]byte("+OK\r\n"))
}

func (cmd *SubCommand) ValidateArgs(message types.Message) error {
	if len(message.Args) != 2 || message.Payload != "" {
		return errors.New("Invalid argument")
	}

	return nil
}
