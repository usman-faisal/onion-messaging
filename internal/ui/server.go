package ui

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"sync"

	"usman-faisal/onion-messaging/internal/trace"
)

const maxHistory = 5000

//go:embed index.html
var page []byte

type hub struct {
	mu      sync.Mutex
	events  [][]byte
	dropped int
	changed chan struct{}
}

func (h *hub) add(b []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.events = append(h.events, b)
	if extra := len(h.events) - maxHistory; extra > 0 {
		h.events = h.events[extra:]
		h.dropped += extra
	}
	close(h.changed)
	h.changed = make(chan struct{})
}

func (h *hub) since(pos int) ([][]byte, int, <-chan struct{}) {
	h.mu.Lock()
	defer h.mu.Unlock()
	start := max(pos-h.dropped, 0)
	batch := append([][]byte(nil), h.events[start:]...)
	return batch, h.dropped + len(h.events), h.changed
}

func (h *hub) collect(pc net.PacketConn) {
	lastSeq := map[string]uint64{}
	buf := make([]byte, 65535)
	for {
		n, _, err := pc.ReadFrom(buf)
		if err != nil {
			log.Printf("stopped collecting events: %v", err)
			return
		}
		var e trace.Event
		if err := json.Unmarshal(buf[:n], &e); err != nil {
			log.Printf("ignoring malformed event: %v", err)
			continue
		}
		if last := lastSeq[e.Node]; last > 0 && e.Seq > last+1 {
			log.Printf("lost %d events from %s", e.Seq-last-1, e.Node)
		}
		lastSeq[e.Node] = e.Seq
		h.add(append([]byte(nil), buf[:n]...))
	}
}

func (h *hub) stream(w http.ResponseWriter, r *http.Request) {
	rc := http.NewResponseController(w)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	fmt.Fprint(w, ": connected\n\n")

	pos := 0
	for {
		batch, next, changed := h.since(pos)
		pos = next
		for _, b := range batch {
			if _, err := fmt.Fprintf(w, "data: %s\n\n", b); err != nil {
				return
			}
		}
		if err := rc.Flush(); err != nil {
			return
		}
		select {
		case <-changed:
		case <-r.Context().Done():
			return
		}
	}
}

func Run(port int) error {
	addr := trace.Addr(port)
	pc, err := net.ListenPacket("udp", addr)
	if err != nil {
		return err
	}
	defer pc.Close()

	h := &hub{changed: make(chan struct{})}
	go h.collect(pc)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	mux.HandleFunc("GET /events", h.stream)

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	log.Printf("visualizer on http://%s", addr)
	return http.Serve(ln, mux)
}
