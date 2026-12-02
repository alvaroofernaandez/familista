package cuentas

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const turnstileVerifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"

// Cloudflare's documented test keys: they always pass. Used in development.
const (
	TurnstileTestSiteKey = "1x00000000000000000000AA"
	TurnstileTestSecret  = "1x0000000000000000000000000000000AA"
)

// verifyTurnstile checks a widget response server-side. Any failure to reach
// Cloudflare counts as a failed challenge (fail closed).
func (s *Service) verifyTurnstile(ctx context.Context, response, ip string) bool {
	if response == "" || len(response) > 2048 || s.cfg.TurnstileSecret == "" {
		return false
	}
	form := url.Values{"secret": {s.cfg.TurnstileSecret}, "response": {response}, "remoteip": {ip}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.TurnstileVerifyURL, strings.NewReader(form.Encode()))
	if err != nil {
		return false
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := s.client.Do(req)
	if err != nil {
		s.log.Warn("turnstile verify", "err", err)
		return false
	}
	defer res.Body.Close()
	var out struct {
		Success    bool     `json:"success"`
		ErrorCodes []string `json:"error-codes"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&out); err != nil {
		s.log.Warn("turnstile verify: decode", "err", err)
		return false
	}
	if !out.Success {
		s.log.Info("turnstile rejected", "codes", out.ErrorCodes)
	}
	return out.Success
}
