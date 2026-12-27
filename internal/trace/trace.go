package trace

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net"
	"strconv"
	"sync"
)

const (
	hexPreview  = 64
	textPreview = 1024
)

type Hop struct {
	Port int    `json:"port"`
	Key  string `json:"key"`
}

type Event struct {
	Node string `json:"node"`
	Seq  uint64 `json:"seq"`
	Kind string `json:"kind"`

	Local  string `json:"local,omitempty"`
	Remote string `json:"remote,omitempty"`

	Circuit uint16 `json:"circuit"`
	Next    uint16 `json:"next"`

	Cmd  string `json:"cmd,omitempty"`
	Msg  string `json:"msg,omitempty"`
	Key  string `json:"key,omitempty"`
	Dest int    `json:"dest,omitempty"`
	Path []Hop  `json:"path,omitempty"`
	Text string `json:"text,omitempty"`

	In      string `json:"in,omitempty"`
	Out     string `json:"out,omitempty"`
	InSize  int    `json:"inSize,omitempty"`
	OutSize int    `json:"outSize,omitempty"`
	Hex     string `json:"hex,omitempty"`
}

var (
	mu   sync.Mutex
	conn net.Conn
	node string
	seq  uint64
)

func Addr(port int) string {
	return net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
}

func Start(name string, port int) error {
	c, err := net.Dial("udp", Addr(port))
	if err != nil {
		return err
	}
	mu.Lock()
	defer mu.Unlock()
	conn, node = c, name
	return nil
}

func Enabled() bool {
	mu.Lock()
	defer mu.Unlock()
	return conn != nil
}

func Emit(e Event) {
	mu.Lock()
	defer mu.Unlock()
	if conn == nil {
		return
	}
	seq++
	e.Node, e.Seq = node, seq
	if len(e.Text) > textPreview {
		e.Text = e.Text[:textPreview] + "..."
	}
	b, err := json.Marshal(e)
	if err != nil {
		return
	}
	conn.Write(b)
}

func Conn(c net.Conn, e Event) {
	e.Local, e.Remote = c.LocalAddr().String(), c.RemoteAddr().String()
	Emit(e)
}

func Cell(kind string, rw any, circuit uint16, cmd string, payload []byte) {
	c, ok := rw.(net.Conn)
	if !ok || !Enabled() {
		return
	}
	Conn(c, Event{
		Kind: kind, Circuit: circuit, Cmd: cmd,
		Out: Fingerprint(payload), OutSize: len(payload), Hex: preview(payload),
	})
}

func Layer(kind string, key []byte, msg string, in, out []byte) {
	if !Enabled() {
		return
	}
	e := Event{
		Kind: kind, Msg: msg,
		In: Fingerprint(in), InSize: len(in),
		Out: Fingerprint(out), OutSize: len(out), Hex: preview(out),
	}
	if key != nil {
		e.Key = Fingerprint(key)
	}
	Emit(e)
}

func Fingerprint(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:4])
}

func preview(b []byte) string {
	return hex.EncodeToString(b[:min(len(b), hexPreview)])
}

type LogWriter struct{}

func (LogWriter) Write(p []byte) (int, error) {
	Emit(Event{Kind: "log", Text: string(p)})
	return len(p), nil
}
