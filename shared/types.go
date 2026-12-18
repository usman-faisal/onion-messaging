package shared

type MessageType uint8

const (
	// handshake
	MsgHandshakeInit MessageType = iota + 1
	MsgHandshakeResp
	MsgHandshakeComplete

	// transport
	MsgTransport
)
