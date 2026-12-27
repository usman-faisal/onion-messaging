package node

import (
	"log"
	"os"
	keyexchange "usman-faisal/onion-messaging/internal/key-exchange"
	"usman-faisal/onion-messaging/internal/registry"
	"usman-faisal/onion-messaging/internal/transport"

	"github.com/flynn/noise"
)

type hop struct {
	send, recv *noise.CipherState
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

		handshakeMsg := transport.WrapHandshakeMessage(uint16(node.Port), msg)

		enc := buildMsg(handshakeMsg, hops, transport.MsgExtend, len(hops)-1)

		err = sess.SendBytes(enc, transport.CmdRelay)
		if err != nil {
			log.Fatal(err)
		}

		m, err := sess.RecieveBytes()
		if err != nil {
			log.Fatal(err)
		}
		reply := peelMsg(m, hops, 0)

		_, send, recv, err := hs.ReadMessage(nil, reply)
		if err != nil {
			log.Fatal(err)
		}

		hops = append(hops, hop{send: send, recv: recv})
	}

	return hops
}

func RunClient(client *Node, nodes []registry.Node) {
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
