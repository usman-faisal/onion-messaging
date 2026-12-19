package transport

type MessageType uint8

const (
	// handshake
	MsgHandshakeInit MessageType = iota + 1
	MsgHandshakeResp
	MsgHandshakeComplete

	// transport
	MsgTransport

	// MsgCell
	// means this message contains another cell
	MsgCell
)
