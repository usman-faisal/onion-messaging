package shared

type MessageType uint8

const (
	MsgHandshakeInit MessageType = iota + 1
	MsgHandshakeResp
	MsgTransport
	MsgHandshakeComplete
)
