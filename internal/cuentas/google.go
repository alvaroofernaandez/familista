package cuentas

import "net/http"

// GoogleConfig enables Google sign-in when ClientID is set.
type GoogleConfig struct {
	ClientID     string
	ClientSecret string
}

type google struct{ cfg GoogleConfig }

func newGoogle(cfg Config, _ *Service) *google { return &google{cfg: cfg.Google} }

func (g *google) enabled() bool { return g.cfg.ClientID != "" }

func (g *google) routes(*http.ServeMux) {}
