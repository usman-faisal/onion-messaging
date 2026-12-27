# Onion Messaging

An onion-routed, end-to-end encrypted messaging network in Go, inspired by Tor and built from raw TCP sockets up. A message travels through three relays, each one peeling off a single layer of encryption, so no single relay knows both who sent it and where it's going.

```mermaid
flowchart LR
    C([You]) -->|4 layers| G[Guard]
    G -->|3 layers| M[Middle]
    M -->|2 layers| E[Exit]
    E -->|1 layer| T([Target])
```

| Node | Knows who sent it | Knows where it's going | Can read it |
|---|---|---|---|
| Guard | yes | no | no |
| Middle | no | no | no |
| Exit | no | yes | no |
| Target | no | yes, it's the target | yes |

## Highlights

- **Circuits built one hop at a time.** The client only ever connects to the guard. It reaches every other node through the circuit built so far, like Tor does.
- **Separate keys for every hop.** Each node gets its own [Noise](https://noiseprotocol.org/) NK handshake, with fresh session keys for every circuit.
- **End-to-end encrypted.** The target is the last handshake in the circuit, so even the exit relay only sees ciphertext.
- **Relays learn very little.** Every link has its own circuit ID, and instructions like "extend to this node" are hidden inside the encryption.
- **Custom binary protocol.** The framing, multi-hop routing and layered encryption are written from scratch. The cryptography itself comes from a Noise library.

## Run

You need Go 1.27.2 or newer. In the project root, build it and start four nodes with a clean registry:

```bash
go build -o onion ./cmd
rm -f registry.json
(for p in 9001 9002 9003 9004; do ./onion -listen $p & sleep 1; done; wait)
```

In a second terminal, send messages to node 9004 through the other three:

```bash
./onion -peer 9004
```

Type a message and press Enter. It shows up in the first terminal as `received: ...`. Press Ctrl+D to stop sending, and Ctrl+C in the first terminal to stop the nodes.

## Watch it work

The visualizer shows every step each node takes: connections, key exchanges, layers going on and coming off, route lookups and forwarded cells. Start it first, in its own terminal:

```bash
./onion -ui 8080
```

Open http://127.0.0.1:8080, then run the nodes and the client as above with `-trace 8080` added:

```bash
(for p in 9001 9002 9003 9004; do ./onion -listen $p -trace 8080 & sleep 1; done; wait)
./onion -peer 9004 -trace 8080   # in another terminal
```

It plays back slowly, since the real thing takes milliseconds. Pause, step with the arrow keys, or click any step to see its raw bytes.

`-trace` is for debugging only. It reports plaintext and routes, which is exactly what onion routing hides. It's off by default and only ever sends to this machine.

## How it works

**Finding nodes.** `registry.json` is a simple shared phone book that maps each port to that node's public key. Nodes add themselves when they start. The client picks three random relays from it, leaving out itself and the target.

**Building the circuit.** The client does a handshake with the guard, then sends it an encrypted "extend" message. The guard connects to the middle and passes the handshake along, without learning the keys it produces. The client repeats this through the middle and the exit until it reaches the target.

**Why Noise NK.** The client already knows each node's public key, so it can be sure it's talking to the real one. The nodes never learn the client's identity. That's the right shape for onion routing.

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
- Safe handling of many circuits at once

This is a learning project that runs on localhost, not a replacement for Tor.
