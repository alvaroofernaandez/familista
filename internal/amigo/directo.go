package amigo

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const defaultHeartbeat = 25 * time.Second

// notify tells the room that something changed. Call it only after the write
// has committed, so a client that refetches sees the new state.
func (s *Service) notify(oid int64, que string) {
	data, _ := json.Marshal(map[string]string{"que": que})
	s.hub.publish(oid, "cambio", data)
}

// handleLive is the Server-Sent Events stream of the room: presence, "cambio"
// (refetch the state) and "sorteo" (the draw happened, play it).
func (s *Service) handleLive(w http.ResponseWriter, r *http.Request, a roomAccess) {
	rc := http.NewResponseController(w)
	// The server's WriteTimeout would cut a long-lived stream; this one only ends with the client.
	rc.SetWriteDeadline(time.Time{})
	var perfil int64
	if err := s.db.QueryRowContext(r.Context(),
		`SELECT p.id FROM perfiles p JOIN miembros m ON m.perfil_id = p.id
		 WHERE m.familia_id = ? AND p.cuenta_id = ? AND p.propio = 1`, a.familia, a.cuenta).Scan(&perfil); err != nil && !isNoRows(err) {
		s.fail(w, "live", err)
		return
	}
	sub := s.hub.join(a.oid, a.cuenta, perfil)
	if sub == nil {
		writeError(w, http.StatusTooManyRequests, "too_many_streams")
		return
	}
	defer s.hub.leave(a.oid, sub)
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, ": connected\n\n")
	rc.Flush()

	beat := time.NewTicker(s.cfg.Heartbeat)
	defer beat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case e, ok := <-sub.ch:
			if !ok {
				return // dropped as too slow: the client reconnects
			}
			if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", e.name, e.data); err != nil {
				return
			}
		case <-beat.C:
			if _, err := s.access(r.Context(), a.oid, a.cuenta); err != nil {
				return // no longer a member (or the check failed): the client reconnects and is refused
			}
			if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
				return
			}
		}
		if rc.Flush() != nil {
			return
		}
	}
}

// CloseStreams ends every open live stream; register it with
// http.Server.RegisterOnShutdown so Shutdown does not wait for them.
func (s *Service) CloseStreams() { s.hub.closeAll() }
