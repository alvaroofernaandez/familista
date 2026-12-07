package cuentas

import (
	"net/http"
	"testing"
)

func TestClientIP(t *testing.T) {
	for _, c := range []struct {
		name, peer, xff, cf, want string
	}{
		{"public peer ignores headers", "203.0.113.5:1234", "198.51.100.1", "198.51.100.2", "203.0.113.5"},
		{"private peer, no XFF", "10.0.0.2:80", "", "", "10.0.0.2"},
		{"proxy hop is the client", "10.0.0.2:80", "198.51.100.1", "", "198.51.100.1"},
		{"spoofed left entries are ignored", "10.0.0.2:80", "1.2.3.4, 198.51.100.1", "", "198.51.100.1"},
		{"non-Cloudflare hop ignores CF-Connecting-IP", "10.0.0.2:80", "198.51.100.1", "9.9.9.9", "198.51.100.1"},
		{"Cloudflare v4 hop uses CF-Connecting-IP", "172.18.0.1:80", "104.16.1.1", "198.51.100.7", "198.51.100.7"},
		{"Cloudflare v4 hop after a spoofed entry", "172.18.0.1:80", "6.6.6.6, 172.64.1.1", "198.51.100.7", "198.51.100.7"},
		{"Cloudflare v6 hop uses CF-Connecting-IP", "[::1]:80", "2606:4700::1", "2001:db8::7", "2001:db8::7"},
		{"Cloudflare hop with a bad CF-Connecting-IP", "10.0.0.2:80", "104.16.1.1", "nope", "104.16.1.1"},
		{"Cloudflare hop without CF-Connecting-IP", "10.0.0.2:80", "104.16.1.1", "", "104.16.1.1"},
		{"just outside a Cloudflare range", "10.0.0.2:80", "104.32.0.1", "9.9.9.9", "104.32.0.1"},
		{"public peer in a Cloudflare range is not trusted", "104.16.1.1:80", "104.16.1.2", "9.9.9.9", "104.16.1.1"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := &http.Request{RemoteAddr: c.peer, Header: http.Header{}}
			if c.xff != "" {
				r.Header.Set("X-Forwarded-For", c.xff)
			}
			if c.cf != "" {
				r.Header.Set("CF-Connecting-IP", c.cf)
			}
			if got := clientIP(r); got != c.want {
				t.Errorf("clientIP = %q, want %q", got, c.want)
			}
		})
	}
}

func TestRateKeySharesABucketPerIPv6Slash64(t *testing.T) {
	for _, c := range []struct{ a, b string }{
		{"2001:db8:1:2::1", "2001:db8:1:2:ffff:ffff:ffff:ffff"},
		{"198.51.100.1", "198.51.100.1"},
	} {
		if rateKey(c.a) != rateKey(c.b) {
			t.Errorf("rateKey(%s) = %q, rateKey(%s) = %q, want the same", c.a, rateKey(c.a), c.b, rateKey(c.b))
		}
	}
	for _, c := range []struct{ a, b string }{
		{"2001:db8:1:2::1", "2001:db8:1:3::1"},
		{"198.51.100.1", "198.51.100.2"},
	} {
		if rateKey(c.a) == rateKey(c.b) {
			t.Errorf("rateKey(%s) and rateKey(%s) share %q", c.a, c.b, rateKey(c.a))
		}
	}
	if got := rateKey("198.51.100.1"); got != "198.51.100.1" {
		t.Errorf("an IPv4 key changed: %q", got)
	}
	if got := rateKey("::ffff:198.51.100.1"); got != "198.51.100.1" {
		t.Errorf("an IPv4-mapped key = %q, want the IPv4 address", got)
	}
	if got := rateKey("nope"); got != "nope" {
		t.Errorf("an unparsable key changed: %q", got)
	}
}
