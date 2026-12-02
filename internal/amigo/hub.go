package amigo

import (
	"encoding/json"
	"slices"
	"sync"
)

// subBuffer is how many events a subscriber may lag behind before it is
// dropped; a dropped stream ends and the browser's EventSource reconnects.
const subBuffer = 16

// MaxStreamsPerCuenta caps the live streams one account may hold open at once.
const MaxStreamsPerCuenta = 6

type event struct {
	name string
	data []byte
}

type sub struct {
	ch     chan event
	cuenta int64
	perfil int64 // the account's own perfil, shown as present; 0 if none
}

// hub fans events out to the open streams of each occasion, in this process.
type hub struct {
	mu    sync.Mutex
	rooms map[int64]map[*sub]struct{}
	open  map[int64]int // open streams per account
}

func newHub() *hub { return &hub{rooms: map[int64]map[*sub]struct{}{}, open: map[int64]int{}} }

// join subscribes and tells the room who is present, the newcomer included.
// It returns nil when the account already holds MaxStreamsPerCuenta streams.
func (h *hub) join(oid, cuenta, perfil int64) *sub {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.open[cuenta] >= MaxStreamsPerCuenta {
		return nil
	}
	h.open[cuenta]++
	s := &sub{ch: make(chan event, subBuffer), cuenta: cuenta, perfil: perfil}
	if h.rooms[oid] == nil {
		h.rooms[oid] = map[*sub]struct{}{}
	}
	h.rooms[oid][s] = struct{}{}
	h.presence(oid)
	return s
}

// leave unsubscribes (a no-op for a dropped subscriber) and updates presence.
func (h *hub) leave(oid int64, s *sub) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.rooms[oid][s]; !ok {
		return
	}
	h.drop(oid, s)
	h.presence(oid)
}

func (h *hub) publish(oid int64, name string, data []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.send(oid, event{name, data})
}

// presence sends the perfiles of the connected accounts, once each. Callers hold mu.
func (h *hub) presence(oid int64) {
	seen := map[int64]bool{}
	conectados := []int64{}
	for s := range h.rooms[oid] {
		if s.perfil != 0 && !seen[s.cuenta] {
			seen[s.cuenta] = true
			conectados = append(conectados, s.perfil)
		}
	}
	slices.Sort(conectados)
	data, _ := json.Marshal(map[string][]int64{"conectados": conectados})
	h.send(oid, event{"presencia", data})
}

// send never blocks: a subscriber whose buffer is full is dropped. Callers hold mu.
func (h *hub) send(oid int64, e event) {
	for s := range h.rooms[oid] {
		select {
		case s.ch <- e:
		default:
			h.drop(oid, s)
		}
	}
}

func (h *hub) drop(oid int64, s *sub) {
	delete(h.rooms[oid], s)
	if h.open[s.cuenta]--; h.open[s.cuenta] <= 0 {
		delete(h.open, s.cuenta)
	}
	close(s.ch)
	if len(h.rooms[oid]) == 0 {
		delete(h.rooms, oid)
	}
}

// closeAll ends every stream, so a graceful server shutdown is not held up by them.
func (h *hub) closeAll() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for oid, room := range h.rooms {
		for s := range room {
			h.drop(oid, s)
		}
	}
}
