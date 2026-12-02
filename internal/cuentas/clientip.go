package cuentas

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// clientIP is the address rate limits key on. X-Forwarded-For is honoured
// only when the direct peer is a loopback or private address (the reverse
// proxy in front of the container); then its rightmost entry, the one the
// proxy appended, is the client. A public peer cannot spoof it.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	peer, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	if !peer.IsLoopback() && !peer.IsPrivate() {
		return peer.String()
	}
	xff := r.Header.Values("X-Forwarded-For")
	if len(xff) == 0 {
		return peer.String()
	}
	last := xff[len(xff)-1]
	if i := strings.LastIndexByte(last, ','); i >= 0 {
		last = last[i+1:]
	}
	if a, err := netip.ParseAddr(strings.TrimSpace(last)); err == nil {
		return a.String()
	}
	return peer.String()
}
