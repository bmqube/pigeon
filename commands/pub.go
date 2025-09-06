package commands

import (
	"errors"
	"fmt"
	"net"
	"strconv"

	"github.com/bmqube/pigeon/subscription"
	"github.com/bmqube/pigeon/types"
)

type PubCommand struct {
}

func (cmd *PubCommand) Excute(conn net.Conn, message types.Message, sm *subscription.SubscriptionManager) {
	if err := cmd.ValidateArgs(message); err != nil {
		conn.Write([]byte(err.Error()))
		return
	}

	subject := message.Args[0]
	length := message.Args[1]
	subs := sm.GetSubscriptions(subject)

	for _, sub := range subs {
		msg := fmt.Sprintf("MSG %s %d %s\r\n%s\r\n",
			subject, sub.SID, length, message.Payload)

		_, err := sub.Conn.Write([]byte(msg))

		if err != nil {
			sm.Unsubscribe(sub.Conn, sub.SID)
			continue
		}
	}

	conn.Write([]byte("+OK\r\n"))
}

func (cmd *PubCommand) ValidateArgs(message types.Message) error {
	if len(message.Args) != 2 || message.Payload == "" {
		return errors.New("Invalid argument")
	}

	leng, err := strconv.Atoi(message.Args[1])
	if err != nil {
		return err
	}

	if leng != len(message.Payload) {
		return errors.New("Invalid argument")
	}

	return nil
}
