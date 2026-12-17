# Onion Messaging

A small peer-to-peer encrypted chat in Go. Two peers connect over TCP, do a [Noise](https://noiseprotocol.org/) XX handshake, and send each other encrypted messages.

Work in progress: messages go directly between peers on localhost. Onion routing isn't built yet.

## Run

You need Go 1.27.2 or newer. Open two terminals in the project root:

```bash
go run ./cmd 8000 8001
```

```bash
go run ./cmd 8001 8000
```

The first argument is your port, the second is your peer's. Once connected, type a message and press Enter.

## Layout

- `cmd/`: the chat program
- `internal/key-exchange/`: handshake and encrypted sessions
- `shared/`: message types and framing
