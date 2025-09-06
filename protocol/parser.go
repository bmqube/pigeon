package protocol

import (
	"bytes"
	"errors"
	"strings"
)

type Message struct {
	Command string
	Args    []string
	Payload string
}

func Deserialize(data []byte) (*Message, error) {
	reader := bytes.NewReader(data)

	rawCommandAndArgs, err := readLine(reader)
	if err != nil {
		return &Message{}, err
	}

	rawPayload, _ := readLine(reader)

	commandAndArgs := strings.Split(string(rawCommandAndArgs), " ")
	payload := string(rawPayload)

	if len(commandAndArgs) < 1 {
		return &Message{}, errors.New("Invalid number of arguments")
	}

	command := strings.ToUpper(commandAndArgs[0])
	args := commandAndArgs[1:]

	return &Message{
		Command: command,
		Args:    args,
		Payload: payload,
	}, nil
}

func readLine(reader *bytes.Reader) ([]byte, error) {
	var line []byte
	for {
		ch, err := reader.ReadByte()
		if err != nil {
			return nil, err
		}
		if ch == '\r' {
			break
		}
		line = append(line, ch)
	}
	// Expecting '\n' after '\r'
	if ch, err := reader.ReadByte(); err != nil || ch != '\n' {
		return nil, err
	}
	return line, nil
}
