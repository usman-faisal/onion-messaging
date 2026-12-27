# Onion Messaging

An end-to-end encrypted, onion-routed messaging network in Go, inspired by Tor and built on raw TCP sockets. Each message passes through three relays (guard, middle, exit) that each remove one layer of encryption, so no single relay knows both who sent it and where it's going. Messages are one-way for now.

**Go · TCP sockets · Noise Protocol · Curve25519 · ChaCha20-Poly1305 · BLAKE2s**

![The visualizer building a circuit one hop at a time, then sending "hello" through the guard, middle and exit to the target, with one encryption layer removed at each node](docs/demo.gif)

*Real nodes, slowed down. [Try it yourself](#run-it).*

| Node | Knows who sent it | Knows where it's going | Can read it |
|---|---|---|---|
| Guard | yes | no | no |
| Middle | no | no | no |
| Exit | no | yes | no |
| Target | no | yes | yes |

## Highlights

- **Live visualizer:** step through real nodes exchanging keys, peeling layers and forwarding cells, down to the raw bytes.
- **Tor-style circuits:** built one hop at a time, with fresh keys for every hop.
- **End-to-end encrypted:** even the exit relay only sees ciphertext.
- **Custom binary protocol:** framing, routing and layered encryption written from scratch, on top of a [Noise](https://noiseprotocol.org/) library.

## Run it

Needs Go 1.27.2 or newer. Start the visualizer and open http://127.0.0.1:8080:

```bash
go build -o onion ./cmd
./onion -ui 8080
```

In a second terminal, start four nodes:

```bash
rm -f registry.json
(for p in 9001 9002 9003 9004; do ./onion -listen $p -trace 8080 & sleep 1; done; wait)
```

In a third, connect to node 9004, type a message and press Enter:

```bash
./onion -peer 9004 -trace 8080
```

Use the arrow keys to step through, or click any step to inspect it.

To run without the visualizer, skip the `-ui` command and drop `-trace 8080`. Messages then show up in the nodes' terminal. Tracing reveals plaintext and routes, so it's for debugging only. It's off by default and never leaves your machine.

## How it works

1. **Find nodes.** Each node adds its port and public key to `registry.json`. The client picks three random relays from it.
2. **Build the circuit.** The client does a handshake with the guard, then extends through it to the middle, the exit and finally the target. Relays pass these handshakes along without learning the keys.
3. **Send a message.** The client adds one layer per hop, starting with the target's. Each relay removes its own and forwards the rest:

```
guard( middle( exit( target( "hello" ))))
```

Everything travels in cells:

```
[length 2 bytes][circuit ID 2 bytes][command 1 byte][payload]
```

The header is plain text so relays can route it. A relay cell's payload is fully encrypted, including the message type.

## Design decisions

- **Noise NK handshakes.** The client verifies each node's public key but never presents one of its own, so it has no identity to leak.
- **One hop at a time.** This costs a round trip per hop, but every circuit gets fresh keys and only the guard sees the client's address.
- **A different circuit ID on every link.** With a shared ID, two relays could compare notes and see they carry the same circuit.
- **The target is the last hop.** Tor's exit sees whatever leaves the network, while this one only sees ciphertext. The catch is that the target has to run this software too.

**What still leaks:**

- **Size:** each layer adds 17 bytes, so a cell's size hints at its position in the circuit.
- **Timing:** someone watching both ends can match messages entering and leaving, a problem Tor has as well.

## Layout

- `cmd/`: entry point and flags
- `internal/node/`: client, relaying and extending circuits
- `internal/key-exchange/`: identity keys, handshakes and sessions
- `internal/circuit/`: each relay's routing table
- `internal/registry/`: node list and relay selection
- `internal/transport/`: cell and message formats
- `internal/trace/`, `internal/ui/`: the visualizer

## What's next

- Replies from the target
- Fixed-size cells
- Closing the whole circuit when one hop fails
- Many concurrent circuits
