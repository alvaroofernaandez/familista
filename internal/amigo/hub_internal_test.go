package amigo

import (
	"testing"
	"time"
)

func TestHubPublishNeverBlocksAndDropsASlowSubscriber(t *testing.T) {
	h := newHub()
	slow := h.join(1, 10, 100)
	fast := h.join(1, 11, 101)
	other := h.join(2, 12, 102)

	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 4*subBuffer; i++ {
			h.publish(1, "cambio", []byte(`{}`))
			for len(fast.ch) > 0 { // the fast one keeps up
				<-fast.ch
			}
		}
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("publish blocked on a slow subscriber")
	}
	n := 0
	for range slow.ch { // closed by the drop: drains what was buffered, then ends
		n++
	}
	if n == 0 || n > subBuffer {
		t.Errorf("slow subscriber received %d events, want 1..%d then a closed channel", n, subBuffer)
	}
	if len(h.rooms[1]) != 1 {
		t.Errorf("room 1 has %d subscribers, want only the fast one", len(h.rooms[1]))
	}
	if len(other.ch) > 1 { // only its own presence
		t.Errorf("another occasion received events: %d", len(other.ch))
	}
	h.leave(1, fast)
	h.leave(1, slow) // leaving after a drop is harmless
	if len(h.rooms[1]) != 0 {
		t.Errorf("room not cleaned up: %v", h.rooms[1])
	}
}

func TestHubCloseAllEndsEveryStream(t *testing.T) {
	h := newHub()
	a, b := h.join(1, 10, 100), h.join(2, 11, 101)
	h.closeAll()
	for _, s := range []*sub{a, b} {
		for range s.ch { // buffered events, then closed
		}
	}
	if len(h.rooms) != 0 {
		t.Errorf("rooms left: %v", h.rooms)
	}
	h.leave(1, a) // harmless afterwards
}
