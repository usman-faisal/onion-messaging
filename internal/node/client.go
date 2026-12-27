package node

import (
	"log"
	"os"
	keyexchange "usman-faisal/onion-messaging/internal/key-exchange"
	"usman-faisal/onion-messaging/internal/registry"
	"usman-faisal/onion-messaging/internal/trace"
	"usman-faisal/onion-messaging/internal/transport"

	"github.com/flynn/noise"
)

type hop struct {
	send, recv *noise.CipherState
	pub        []byte
}

func buildMsg(msg []byte, cc []hop, msgType transport.MessageType, pos int) []byte {
	wrapped, err := transport.WrapMessage(msg, msgType)
	if err != nil {
		log.Fatal(err)
	}
	if pos < 0 {
		return wrapped
	}
	hop := cc[pos]
	enc, err := hop.send.Encrypt(nil, nil, wrapped)
	if err != nil {
		log.Fatal(err)
	}
	trace.Layer("encrypt", hop.pub, msgType.String(), msg, enc)
	return buildMsg(enc, cc, transport.MsgTransport, pos-1)
}

func peelMsg(b []byte, cc []hop, pos int) []byte {
	m, err := transport.UnwrapMessage(b)
	if err != nil {
		log.Fatal(err)
	}
	if pos >= len(cc) || m.MessageType != transport.MsgTransport {
		return m.Message
	}
	pt, err := cc[pos].recv.Decrypt(nil, nil, m.Message)
	if err != nil {
		log.Fatal(err)
	}
	if inner, err := transport.UnwrapMessage(pt); err == nil {
		trace.Layer("decrypt", cc[pos].pub, inner.MessageType.String(), m.Message, inner.Message)
	}
	return peelMsg(pt, cc, pos+1)
}

func buildHandshake(sess *keyexchange.Session, nodes []registry.Node) []hop {
	var hops []hop
	for _, node := range nodes {
		hs, err := keyexchange.NewHandshakeState(noise.DHKey{}, node.StaticPub, true)
		if err != nil {
			log.Fatal(err)
		}

		msg, _, _, err := hs.WriteMessage(nil, nil)
		if err != nil {
			log.Fatal(err)
		}

		trace.Emit(trace.Event{Kind: "handshake", Key: trace.Fingerprint(node.StaticPub)})
		handshakeMsg := transport.WrapHandshakeMessage(uint16(node.Port), msg)

		enc := buildMsg(handshakeMsg, hops, transport.MsgExtend, len(hops)-1)

		err = sess.Send(enc)
		if err != nil {
			log.Fatal(err)
		}

		m, err := sess.Receive()
		if err != nil {
			log.Fatal(err)
		}
		reply := peelMsg(m, hops, 0)

		_, send, recv, err := hs.ReadMessage(nil, reply)
		if err != nil {
			log.Fatal(err)
		}

		trace.Emit(trace.Event{Kind: "session", Key: trace.Fingerprint(node.StaticPub)})
		hops = append(hops, hop{send: send, recv: recv, pub: node.StaticPub})
	}

	return hops
}

func RunClient(client *Node, nodes []registry.Node) {
	path := make([]trace.Hop, len(nodes))
	for i, n := range nodes {
		path[i] = trace.Hop{Port: n.Port, Key: trace.Fingerprint(n.StaticPub)}
	}
	trace.Emit(trace.Event{Kind: "path", Path: path})

	sess, err := client.Dial(nodes[0])
	if err != nil {
		log.Fatal(err)
	}
	defer sess.Close()

	hops := buildHandshake(sess, nodes[1:])

	if err := SendLines(sess, hops, os.Stdin); err != nil {
		log.Printf("failed to read input: %v", err)
	}
}
