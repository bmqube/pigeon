package commands

import (
	"net"

	"github.com/bmqube/pigeon/subscription"
	"github.com/bmqube/pigeon/types"
)

type Command interface {
	Execute(conn net.Conn, message types.Message, sm *subscription.SubscriptionManager)
	ValidateArgs(message types.Message) error
}
