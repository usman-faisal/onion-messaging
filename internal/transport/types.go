package transport

type MessageType uint8

const (
	// handshake
	MsgHandshakeInit MessageType = iota + 1
	MsgHandshakeResp
	MsgHandshakeComplete

	// contains the actual msg/data
	MsgTransport

	// means this message contains another cell
	MsgExtend
)

type Command uint8

const (
	CmdHandshake Command = iota + 1

	CmdRelay
)
