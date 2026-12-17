package keyexchange

import (
	"crypto/rand"
	"log"
	"net"
	"usman-faisal/onion-messaging/shared"

	"github.com/flynn/noise"
)

type Handshake struct {
	H *noise.HandshakeState
}

func NewHandshake() *Handshake {
	cs := noise.NewCipherSuite(noise.DH25519, noise.CipherChaChaPoly, noise.HashBLAKE2s)
	static, _ := cs.GenerateKeypair(rand.Reader)

	hs, _ := noise.NewHandshakeState(noise.Config{
		CipherSuite:   cs,
		Random:        rand.Reader,
		Pattern:       noise.HandshakeXX,
		Initiator:     true,
		StaticKeypair: static,
	})

	return &Handshake{
		H: hs,
	}
}

func (hs *Handshake) InitiateHandShake(conn net.Conn) {
	msg, _, _, _ := hs.H.WriteMessage(nil, nil)

	wrappedMessage, _ := shared.WrapMessage(msg, shared.MsgHandshakeInit)
	_, err := conn.Write(wrappedMessage)

	if err != nil {
		log.Println("error doing handshake ", err)
	}
}

func (hs *Handshake) RecieveHandshake(payload []byte, conn net.Conn) {
	var out []byte
	msg, cs1, cs2, err := hs.H.ReadMessage(out, payload)

	if err != nil {
		log.Println("error doing handshake ", err)
	}

	if cs1 == nil && cs2 == nil {
		m, err := shared.WrapMessage(msg, shared.MsgHandshakeResp)
		if err != nil {
			log.Println("error doing handshake ", err)
		}
		conn.Write(m)
	}

	// handshake completed save ciphers somewhere idk
	log.Println("saved cs", cs1, cs2)
}
