package listas

import (
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	vistaTTL = 10 * time.Minute
	// maxVistas bounds the memory of the links read ahead: each may hold a photo of maxImageBytes.
	maxVistas = 32
)

// vistas keeps the links read ahead for a few minutes, so saving the wish does
// not ask the shop again. The key carries the account: what one person looks at
// says nothing to another.
type vistas struct {
	mu   sync.Mutex
	read map[vistaKey]leida
}

type vistaKey struct {
	cuentaID int64
	link     string
}

type leida struct {
	preview Preview
	image   *Image
	at      time.Time
}

func (v *vistas) get(k vistaKey, now time.Time) (leida, bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	l, ok := v.read[k]
	return l, ok && now.Sub(l.at) < vistaTTL
}

// put keeps l, dropping what has expired and, when full, the oldest.
func (v *vistas) put(k vistaKey, l leida) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.read == nil {
		v.read = map[vistaKey]leida{}
	}
	delete(v.read, k)
	var oldest vistaKey
	for key, kept := range v.read {
		if l.at.Sub(kept.at) >= vistaTTL {
			delete(v.read, key)
		} else if first, ok := v.read[oldest]; !ok || kept.at.Before(first.at) {
			oldest = key
		}
	}
	if len(v.read) >= maxVistas {
		delete(v.read, oldest)
	}
	v.read[k] = l
}

// readLink is fetchPreview through what the account has just read. A link that
// could not be read is not kept: saving gives the shop another chance.
func (s *Service) readLink(r *http.Request, v Viewer, link string) (Preview, *Image) {
	k, now := vistaKey{v.CuentaID, link}, s.cfg.Now()
	if l, ok := s.vistas.get(k, now); ok {
		return l.preview, l.image
	}
	p, img := s.fetchPreview(r.Context(), link)
	if p != (Preview{}) {
		s.vistas.put(k, leida{p, img, now})
	}
	return p, img
}

// handleVista reads a link before its wish is saved, to fill the form in.
func (s *Service) handleVista(w http.ResponseWriter, r *http.Request, v Viewer) {
	var in struct {
		Enlace string `json:"enlace"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	link := strings.TrimSpace(in.Enlace)
	if !validLink(link) {
		writeError(w, http.StatusBadRequest, "invalid_enlace")
		return
	}
	if ok, wait := s.vistaLimit.Allow(strconv.FormatInt(v.CuentaID, 10), s.cfg.Now()); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(int(wait/time.Second)+1))
		writeError(w, http.StatusTooManyRequests, "rate_limited")
		return
	}
	p, img := s.readLink(r, v, link)
	if p.Title == "" && img == nil {
		writeError(w, http.StatusUnprocessableEntity, "sin_vista")
		return
	}
	out := map[string]any{"titulo": p.Title, "sitio": p.SiteName, "precioCents": nil, "imagen": ""}
	if p.PriceCents > 0 {
		out["precioCents"] = p.PriceCents
	}
	if img != nil {
		out["imagen"] = "data:" + img.Type + ";base64," + base64.StdEncoding.EncodeToString(img.Data)
	}
	writeJSON(w, http.StatusOK, out)
}
