package transport

import "fmt"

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

func (t MessageType) String() string {
	switch t {
	case MsgHandshakeInit:
		return "handshake-init"
	case MsgHandshakeResp:
		return "handshake-resp"
	case MsgHandshakeComplete:
		return "handshake-complete"
	case MsgTransport:
		return "transport"
	case MsgExtend:
		return "extend"
	}
	return fmt.Sprintf("unknown(%d)", uint8(t))
}

func (c Command) String() string {
	switch c {
	case CmdHandshake:
		return "handshake"
	case CmdRelay:
		return "relay"
	}
	return fmt.Sprintf("unknown(%d)", uint8(c))
}
