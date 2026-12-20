# Onion Messaging

A small encrypted messaging network in Go, built as a learning project. The goal is onion routing: a message travels through a few relay nodes, each one peeling off a layer of encryption, so no single node knows both who sent it and where it's going.

Right now two nodes can find each other through a local registry, do a [Noise](https://noiseprotocol.org/) NK handshake, and send each other encrypted messages directly. Relaying through several hops is the next step.

## Run

You need Go 1.27.2 or newer. Open two terminals in the project root.

Start a node that listens on port 9000:

```bash
go run ./cmd -listen 9000
```

Then start a node that connects to it:

```bash
go run ./cmd -peer 9000
```

Type a message in the second terminal and press Enter. It shows up in the first one. Press Ctrl+D to stop sending.

You can also do both at once, for example `go run ./cmd -listen 9001 -peer 9000`. That node receives messages in the background while you type. It stops when you stop typing.

Start the listener first. The node you dial has to be in the registry already, otherwise the dialer stops with "not in the registry".

## How it works

### Identity keys

Every node that listens has a long-term key pair. The private key is saved in `keys/<port>.key` the first time the node runs and reused after that, so a node keeps the same identity across restarts. A node that only dials doesn't need one and gets a throwaway key each run.

### The registry

`registry.json` is a simple shared phone book: it maps each port to that node's public key. A listening node adds itself when it starts. A dialing node looks up the peer's public key there before connecting.

### The handshake

Nodes use the Noise NK pattern. The dialer already knows the listener's public key from the registry, and the listener never learns who the dialer is. That's the right shape for onion routing: you want to be sure you're talking to the real relay, but the relay shouldn't be able to identify you.

It takes two messages. If the dialer has the wrong key for the listener, the listener can't decrypt the first message and closes the connection.

### Cells

Everything on the wire is sent as a cell:

```
[length 2 bytes][circuit ID 2 bytes][command 1 byte][payload]
```

The header is plain text, because a relay needs to read it to know where to send the cell. The command says what kind of cell it is: a handshake or a relay cell.

Inside a relay cell, the payload is an encrypted message:

```
encrypted( [message type 1 byte][data] )
```

The message type sits inside the encryption, so anything added to the message later, like a destination, stays hidden from anyone watching the connection.

## Layout

- `cmd/`: reads the flags and wires everything together
- `internal/node/`: listening for connections, dialing peers, sending and receiving
- `internal/key-exchange/`: identity keys, the NK handshake, and encrypted sessions
- `internal/registry/`: the `registry.json` phone book, plus picking nodes for a circuit
- `internal/circuit/`: the table a relay will use to know where to forward each circuit
- `internal/transport/`: cells, messages, and reading and writing them over a connection

## What's next

- Build a three-hop circuit: connect to the first relay, then ask it to extend the circuit to the next one, and so on
- Wrap each message in one layer of encryption per hop, so every relay peels off exactly one
- Let relays forward cells using the circuit table
- Fixed-size cells, so message sizes don't give anything away

## Things to know

- Everything runs on localhost for now.
- `keys/` holds private keys and `registry.json` is local test data. Don't commit either of them.
- If two nodes start at almost the same moment, they can clash while writing `registry.json`. Start them a second or so apart.
