# Onion Messaging

An onion-routed, end-to-end encrypted messaging network in Go, inspired by Tor and built from raw TCP sockets up. A message travels through three relays, each one peeling off a single layer of encryption, so no single relay knows both who sent it and where it's going.

**Go · TCP sockets · Noise Protocol · Curve25519 · ChaCha20-Poly1305 · BLAKE2s**

![The visualizer building a circuit one hop at a time, then sending "hello" through the guard, middle and exit to the target, with one encryption layer removed at each node](docs/demo.gif)

*Real nodes, slowed down. The circuit is built first, then "hello" is sent through it. [Try it yourself](#run-it).*

| Node | Knows who sent it | Knows where it's going | Can read it |
|---|---|---|---|
| Guard | yes | no | no |
| Middle | no | no | no |
| Exit | no | yes | no |
| Target | no | yes, it's the target | yes |

## Highlights

- **A visualizer that shows everything.** Watch real nodes exchange keys, peel layers and forward cells, one step at a time, down to the raw bytes.
- **Circuits built one hop at a time.** The client only ever connects to the guard. It reaches every other node through the circuit built so far, like Tor does.
- **Separate keys for every hop.** Each node gets its own [Noise](https://noiseprotocol.org/) NK handshake, with fresh session keys for every circuit.
- **End-to-end encrypted.** The target is the last handshake in the circuit, so even the exit relay only sees ciphertext.
- **Relays learn very little.** Every link has its own circuit ID, and instructions like "extend to this node" are hidden inside the encryption.
- **Custom binary protocol.** The framing, multi-hop routing and layered encryption are written from scratch. The cryptography itself comes from a Noise library.

## Run it

You need Go 1.27.2 or newer. Build it and start the visualizer:

```bash
go build -o onion ./cmd
./onion -ui 8080
```

Open http://127.0.0.1:8080. In a second terminal, start four nodes with a clean registry:

```bash
rm -f registry.json
(for p in 9001 9002 9003 9004; do ./onion -listen $p -trace 8080 & sleep 1; done; wait)
```

In a third, connect to node 9004 through the other three, then type a message and press Enter:

```bash
./onion -peer 9004 -trace 8080
```

The real thing takes milliseconds, so the page plays it back slowly. Pause, step with the arrow keys, or click any step to inspect it. Press Ctrl+D to stop sending and Ctrl+C to stop the nodes.

**Without the visualizer:** skip the first terminal's `-ui` command and leave out `-trace 8080`. Messages show up in the nodes' terminal as `received: ...`. Tracing is for debugging only: it reports plaintext and routes, which is exactly what onion routing hides. It's off by default and only ever sends to this machine.

## How it works

**Finding nodes.** `registry.json` is a simple shared phone book that maps each port to that node's public key. Nodes add themselves when they start. The client picks three random relays from it, leaving out itself and the target.

**Building the circuit.** The client does a handshake with the guard, then sends it an encrypted "extend" message. The guard connects to the middle and passes the handshake along, without learning the keys it produces. The client repeats this through the middle and the exit until it reaches the target.

**Sending a message.** The client encrypts for the target first, then the exit, the middle and the guard:

```
guard( middle( exit( target( "hello" ))))
```

Each relay removes its own layer, looks up the circuit in its routing table, and forwards what's left. On the way back, each relay adds a layer and the client peels them all.

**On the wire.** Everything is sent as a cell:

```
[length 2 bytes][circuit ID 2 bytes][command 1 byte][payload]
```

The header is plain text so relays can route it. Everything inside a relay cell's payload is encrypted, including the message type.

## Design decisions

**Noise NK for the handshakes.** In NK, the client knows the node's public key in advance but never presents one of its own. The client can be sure it's talking to the real node, while the node learns nothing about who's asking. A mutual handshake would have given the client an identity to leak.

**Building the circuit one hop at a time.** Extending through the existing circuit costs an extra round trip for every hop. In return, each node adds its own one-time key to the handshake, so every circuit gets fresh keys, and only the guard ever sees the client's address.

**A different circuit ID on every link.** One ID for the whole path would be simpler, but two relays could compare notes and instantly see they carry the same circuit. With separate IDs, each relay keeps a small table that maps one link to the next.

**The target is the last hop.** Tor's exit sees whatever leaves the network. Here the target does its own handshake through the circuit, so the exit only handles ciphertext. The catch is that the target has to run this software too.

**What still leaks.** Each layer adds 17 bytes (a 16-byte authentication tag and a 1-byte message type), so cells shrink at every hop and their size hints at where they are in the circuit. Fixed-size cells would fix that. Timing is harder: someone watching both ends can match up when messages enter and leave, a problem Tor has as well.

## Layout

- `cmd/`: reads the flags and wires everything together
- `internal/node/`: the client, plus relaying cells and extending circuits
- `internal/key-exchange/`: identity keys, the NK handshake, and encrypted sessions
- `internal/circuit/`: the table relays use to route each circuit
- `internal/registry/`: the phone book, plus picking nodes for a circuit
- `internal/transport/`: cells, messages, and reading and writing them over a connection
- `internal/trace/`: reports each step to the visualizer, when turned on
- `internal/ui/`: the visualizer's server and web page

## What's next

- Replies from the target: relays can already send data back, but for now it's only used to build the circuit
- Fixed-size cells, so message sizes don't give anything away
- Closing the whole circuit when one hop fails
- Support for many concurrent circuits
