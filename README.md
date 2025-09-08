# Pigeon: A Minimal NATS-like Server in Go

Pigeon is a lightweight, educational clone of the [NATS](https://nats.io/) messaging server, written in Go. It implements a subset of the NATS protocol, supporting basic publish/subscribe messaging over TCP.

## Features
- **TCP Server**: Listens for client connections on a configurable port (default: `42069`).
- **NATS-like Protocol**: Handles commands such as `CONNECT`, `PING`, `PONG`, `PUB`, and `SUB`.
- **Publish/Subscribe**: Clients can subscribe to subjects and publish messages to them.
- **Subscription Management**: Tracks subscriptions and delivers published messages to all subscribers.
- **Connection Management**: Tracks active client connections and their last activity.

## Project Structure
```
Pigeons/
├── main.go                  # Entry point, starts the server
├── server/
│   ├── server.go            # Server setup and connection accept loop
│   └── connectionHandler.go # Handles per-connection protocol logic
├── commands/                # Command implementations (PUB, SUB, PING, etc.)
│   ├── interface.go         # Command interface
│   ├── registry.go          # Command registry
│   ├── connect.go           # CONNECT command
│   ├── ping.go              # PING command
│   ├── pong.go              # PONG command
│   ├── pub.go               # PUB command (publish)
│   └── sub.go               # SUB command (subscribe)
├── protocol/
│   └── deserializer.go      # Protocol parsing and deserialization
├── connection/
│   └── manager.go           # Connection tracking
├── subscription/
│   └── manager.go           # Subscription tracking
├── types/
│   ├── message.go           # Message struct
│   ├── connection.go        # Connection struct
│   └── subscription.go      # Subscription struct
└── go.mod                   # Go module definition
```

## Protocol Overview
- **CONNECT**: Client initiates a connection.
- **PING/PONG**: Keepalive and health check.
- **SUB <subject> <sid>**: Subscribe to a subject with a subscription ID.
- **PUB <subject> <size>\r\n<payload>\r\n**: Publish a message to a subject.

## Example Usage
1. **Start the server:**
   ```sh
   go run main.go
   ```
2. **Connect with telnet or netcat:**
   ```sh
   nc localhost 42069
   ```
3. **Send commands:**
   - Subscribe: `SUB foo 1\r\n`
   - Publish: `PUB foo 5\r\nhello\r\n`
   - Ping: `PING\r\n`

## Development Notes
- The code is modular, with each command in its own file.
- The protocol parser (`protocol/deserializer.go`) reads and parses client commands, including multi-line commands like `PUB`.
- The server is single-node and does not persist messages.

## License
MIT
