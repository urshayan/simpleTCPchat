# TCP Chat (Learning Purposes)

A terminal-based multi-client chat application written in Go using only the standard library.

## Architecture

```
                     ┌─────────────────────────────┐
                     │          SERVER             │
                     │                             │
  client ──TCP──►    │  handleClient() goroutine   │
  client ──TCP──►    │  handleClient() goroutine   │──► hub goroutine
  client ──TCP──►    │  handleClient() goroutine   │         │
                     │                             │    broadcasts to
                     └─────────────────────────────┘    all clients
```

Each client gets two goroutines: one for reading (incoming messages)
and one for writing (outgoing messages). The hub owns the client
registry and is the only goroutine that accesses it — no mutexes needed.

## Running

```bash
# 1. Clone / enter the project
cd tcp-chat

# 2. Start the server
go run server/main.go

# 3. Connect clients (each in a new terminal)
go run client/client.go

# 4. Connect to a remote server
go run client/main.go 192.168.1.100:8080
```

## Commands

| Command | Description          |
|---------|----------------------|
| /list   | Show online users    |
| /quit   | Disconnect cleanly   |
| Ctrl+C  | Force quit (server or client) |

## Go Concepts Demonstrated

- `net.Listen` / `net.Dial` — TCP server and client setup
- `goroutines` — concurrent client handling
- `channels` — goroutine communication without shared memory
- `select` — multiplexing channel operations
- `bufio.Scanner` — line-delimited reading over TCP streams
- `defer` — guaranteed resource cleanup
- `os/signal` — graceful shutdown on Ctrl+C
- Interfaces — `net.Conn` as `io.Reader` + `io.Writer`

## Project Structure

```
tcp-chat/
├── go.mod
├── README.md
├ tcp-chat/
├── server/
│   └── main.go    # Hub, listener, handleClient, reader, writer
└── client/
    └── client.go    # Dial, receiveMessages, sendMessages
```
