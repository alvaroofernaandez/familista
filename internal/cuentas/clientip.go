package cuentas

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// cloudflare lists Cloudflare's published edge ranges (cloudflare.com/ips-v4
// and ips-v6). Review it when Cloudflare announces new ones.
var cloudflare = func() []netip.Prefix {
	var out []netip.Prefix
	for _, p := range []string{
		"173.245.48.0/20", "103.21.244.0/22", "103.22.200.0/22", "103.31.4.0/22", "141.101.64.0/18",
		"108.162.192.0/18", "190.93.240.0/20", "188.114.96.0/20", "197.234.240.0/22", "198.41.128.0/17",
		"162.158.0.0/15", "104.16.0.0/13", "104.24.0.0/14", "172.64.0.0/13", "131.0.72.0/22",
		"2400:cb00::/32", "2606:4700::/32", "2803:f800::/32", "2405:b500::/32", "2405:8100::/32",
		"2a06:98c0::/29", "2c0f:f248::/32",
	} {
		out = append(out, netip.MustParsePrefix(p))
	}
	return out
}()

func isCloudflare(a netip.Addr) bool {
	for _, p := range cloudflare {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

// clientIP is the address rate limits key on. X-Forwarded-For is honoured
// only when the direct peer is a loopback or private address (the reverse
// proxy in front of the container); then its rightmost entry, the one the
// proxy appended, is the client. A public peer cannot spoof it. Behind
// Cloudflare that entry is an edge address: when it lies in a Cloudflare
// range, CF-Connecting-IP names the real client.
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
		if isCloudflare(a.Unmap()) {
			if c, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get("CF-Connecting-IP"))); err == nil {
				return c.String()
			}
		}
		return a.String()
	}
	return peer.String()
}

// rateKey is the key per-IP rate limits use: an IPv6 client is keyed on its /64,
// since one subscriber holds the whole prefix and could rotate through it. The
// Turnstile remoteip keeps the full address from clientIP.
func rateKey(ip string) string {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}
	a = a.Unmap()
	if a.Is4() {
		return a.String()
	}
	p, _ := a.Prefix(64)
	return p.String()
}
