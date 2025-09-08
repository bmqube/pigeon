package protocol

import (
	"bufio"
	"errors"
	"io"
	"strconv"
	"strings"

	"github.com/bmqube/pigeon/types"
)

func Deserialize(reader io.Reader) (*types.Message, error) {
	bufReader, ok := reader.(*bufio.Reader)
	if !ok {
		bufReader = bufio.NewReader(reader)
	}

	// Read the command line
	cmdLine, err := bufReader.ReadString('\n')
	if err != nil {
		return &types.Message{}, err
	}

	cmdLine = strings.TrimRight(cmdLine, "\r\n")
	commandAndArgs := strings.Fields(cmdLine)
	if len(commandAndArgs) < 1 {
		return &types.Message{}, errors.New("Invalid number of arguments")
	}

	command := strings.ToUpper(commandAndArgs[0])
	args := commandAndArgs[1:]

	msg := &types.Message{
		Command: command,
		Args:    args,
	}

	// Special handling for PUB: expect payload after command line
	if command == "PUB" && len(args) >= 2 {
		sizeIdx := len(args) - 1
		size, err := strconv.Atoi(args[sizeIdx])
		if err == nil && size > 0 {
			payload := make([]byte, size+2) // +2 for \r\n
			_, err := io.ReadFull(bufReader, payload)
			if err == nil {
				msg.Payload = string(payload[:size])
			}
		}
	}

	return msg, nil
}
