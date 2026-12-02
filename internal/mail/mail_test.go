package mail_test

import (
	"bufio"
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"errors"
	"io"
	"math/big"
	"mime"
	"mime/multipart"
	"net"
	netmail "net/mail"
	"strings"
	"testing"
	"time"

	"github.com/alvaroofernaandez/familista/internal/mail"
)

func sample() mail.Message {
	return mail.Message{
		To:      "lucia@ejemplo.es",
		Subject: "Tu enlace para entrar en Familista",
		Text:    "Abre este enlace: https://f.test/entrar/enlace?t=abc\nCódigo: 123456\n",
		HTML:    "<p>Abre este <a href=\"https://f.test/entrar/enlace?t=abc\">enlace</a></p>",
	}
}

// selfSigned returns a TLS certificate for 127.0.0.1 and a pool trusting it.
func selfSigned(t *testing.T) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "127.0.0.1"},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(cert)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, pool
}

type received struct {
	auth, from, to string
	data           string
}

// fakeSMTP serves one SMTP session over implicit TLS and reports what it got.
func fakeSMTP(t *testing.T) (addr string, pool *x509.CertPool, got <-chan received) {
	t.Helper()
	return fakeSMTPQuit(t, true)
}

// fakeSMTPQuit is fakeSMTP; with answerQuit false it hangs up on QUIT without a reply.
func fakeSMTPQuit(t *testing.T, answerQuit bool) (addr string, pool *x509.CertPool, got <-chan received) {
	t.Helper()
	cert, pool := selfSigned(t)
	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{cert}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	out := make(chan received, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		var r received
		br := bufio.NewReader(conn)
		say := func(s string) { io.WriteString(conn, s+"\r\n") }
		say("220 fake ESMTP")
		for {
			line, err := br.ReadString('\n')
			if err != nil {
				return
			}
			line = strings.TrimRight(line, "\r\n")
			cmd := strings.ToUpper(line)
			switch {
			case strings.HasPrefix(cmd, "EHLO"):
				say("250-fake")
				say("250 AUTH PLAIN")
			case strings.HasPrefix(cmd, "AUTH PLAIN"):
				r.auth = strings.TrimSpace(line[len("AUTH PLAIN"):])
				say("235 ok")
			case strings.HasPrefix(cmd, "MAIL FROM:"):
				r.from = line[len("MAIL FROM:"):]
				say("250 ok")
			case strings.HasPrefix(cmd, "RCPT TO:"):
				r.to = line[len("RCPT TO:"):]
				say("250 ok")
			case cmd == "DATA":
				say("354 go")
				var b strings.Builder
				for {
					l, err := br.ReadString('\n')
					if err != nil {
						return
					}
					if l == ".\r\n" {
						break
					}
					b.WriteString(l)
				}
				r.data = b.String()
				say("250 queued")
			case cmd == "QUIT":
				if answerQuit {
					say("221 bye")
				}
				out <- r
				return
			default:
				say("250 ok")
			}
		}
	}()
	return ln.Addr().String(), pool, out
}

func TestSMTPSendsMultipartOverImplicitTLS(t *testing.T) {
	addr, pool, got := fakeSMTP(t)
	s := mail.NewResend("re_test_key", "Familista <hola@alvarofernandez.dev>")
	s.Addr = addr
	s.TLSConfig = &tls.Config{RootCAs: pool, ServerName: "127.0.0.1"}

	if err := s.Send(context.Background(), sample()); err != nil {
		t.Fatalf("send: %v", err)
	}
	var r received
	select {
	case r = <-got:
	case <-time.After(5 * time.Second):
		t.Fatal("fake server got no complete session")
	}

	auth, _ := base64.StdEncoding.DecodeString(r.auth)
	if string(auth) != "\x00resend\x00re_test_key" {
		t.Errorf("auth = %q", auth)
	}
	if r.from != "<hola@alvarofernandez.dev>" || r.to != "<lucia@ejemplo.es>" {
		t.Errorf("envelope from=%q to=%q", r.from, r.to)
	}

	msg, err := netmail.ReadMessage(strings.NewReader(r.data))
	if err != nil {
		t.Fatalf("parse message: %v", err)
	}
	subject, _ := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
	if subject != sample().Subject {
		t.Errorf("subject = %q", subject)
	}
	if from := msg.Header.Get("From"); !strings.Contains(from, "hola@alvarofernandez.dev") {
		t.Errorf("From = %q", from)
	}
	if msg.Header.Get("Message-Id") == "" || msg.Header.Get("Date") == "" {
		t.Error("missing Message-ID or Date")
	}
	mt, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if err != nil || mt != "multipart/alternative" {
		t.Fatalf("content type %q: %v", mt, err)
	}
	mr := multipart.NewReader(msg.Body, params["boundary"])
	parts := map[string]string{}
	for {
		p, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(p) // multipart decodes quoted-printable
		ct, _, _ := mime.ParseMediaType(p.Header.Get("Content-Type"))
		parts[ct] = string(b)
	}
	if !strings.Contains(parts["text/plain"], "Código: 123456") {
		t.Errorf("text part = %q", parts["text/plain"])
	}
	if !strings.Contains(parts["text/html"], `href="https://f.test/entrar/enlace?t=abc"`) {
		t.Errorf("html part = %q", parts["text/html"])
	}
}

func TestSMTPRejectsHeaderInjection(t *testing.T) {
	s := mail.NewResend("k", "Familista <hola@alvarofernandez.dev>")
	s.Addr = "127.0.0.1:1" // never dialled
	for _, m := range []mail.Message{
		{To: "a@b.es\r\nBcc: x@y.es", Subject: "s", Text: "t"},
		{To: "a@b.es", Subject: "s\r\nBcc: x@y.es", Text: "t"},
		{To: "not an address", Subject: "s", Text: "t"},
	} {
		if err := s.Send(context.Background(), m); !errors.Is(err, mail.ErrInvalidMessage) {
			t.Errorf("%q / %q: err = %v, want ErrInvalidMessage", m.To, m.Subject, err)
		}
	}
}

func TestLogSenderPrintsRecipientSubjectAndText(t *testing.T) {
	var buf bytes.Buffer
	if err := mail.NewLog(&buf).Send(context.Background(), sample()); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{"lucia@ejemplo.es", sample().Subject, "https://f.test/entrar/enlace?t=abc", "123456"} {
		if !strings.Contains(out, want) {
			t.Errorf("log output lacks %q:\n%s", want, out)
		}
	}
}

func TestSMTPEmbedsReferencedInlineImages(t *testing.T) {
	addr, pool, got := fakeSMTP(t)
	s := mail.NewResend("re_test_key", "Familista <hola@alvarofernandez.dev>")
	s.Addr = addr
	s.TLSConfig = &tls.Config{RootCAs: pool, ServerName: "127.0.0.1"}
	png := []byte("\x89PNG\r\n\x1a\nfake-logo")
	s.Inline = []mail.Inline{
		{CID: "familista-logo", ContentType: "image/png", Data: png},
		{CID: "unused", ContentType: "image/png", Data: []byte("nope")},
	}
	m := sample()
	m.HTML = `<p><img src="cid:familista-logo" alt="Familista"></p>`

	if err := s.Send(context.Background(), m); err != nil {
		t.Fatalf("send: %v", err)
	}
	r := <-got
	msg, err := netmail.ReadMessage(strings.NewReader(r.data))
	if err != nil {
		t.Fatal(err)
	}
	mt, params, _ := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if mt != "multipart/alternative" {
		t.Fatalf("top level = %q, want multipart/alternative (text first, then the related html)", mt)
	}
	var html string
	var image []byte
	var cid string
	mr := multipart.NewReader(msg.Body, params["boundary"])
	for {
		p, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		ct, cp, _ := mime.ParseMediaType(p.Header.Get("Content-Type"))
		if ct != "multipart/related" {
			continue
		}
		rr := multipart.NewReader(p, cp["boundary"])
		for {
			q, err := rr.NextPart()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			qt, _, _ := mime.ParseMediaType(q.Header.Get("Content-Type"))
			b, _ := io.ReadAll(q)
			switch qt {
			case "text/html":
				html = string(b)
			case "image/png":
				cid = q.Header.Get("Content-Id")
				if q.Header.Get("Content-Transfer-Encoding") == "base64" {
					image, _ = base64.StdEncoding.DecodeString(strings.Join(strings.Fields(string(b)), ""))
				}
				if d := q.Header.Get("Content-Disposition"); !strings.HasPrefix(d, "inline") {
					t.Errorf("disposition = %q, want inline", d)
				}
			}
		}
	}
	if !strings.Contains(html, `src="cid:familista-logo"`) {
		t.Errorf("html part = %q", html)
	}
	if cid != "<familista-logo>" || !bytes.Equal(image, png) {
		t.Errorf("inline part cid=%q bytes ok=%v", cid, bytes.Equal(image, png))
	}
	if strings.Contains(r.data, "nope") || strings.Contains(r.data, "<unused>") {
		t.Error("an image the HTML does not reference was attached")
	}
}

func TestSMTPWithoutReferencedImagesStaysPlainAlternative(t *testing.T) {
	addr, pool, got := fakeSMTP(t)
	s := mail.NewResend("k", "Familista <hola@alvarofernandez.dev>")
	s.Addr = addr
	s.TLSConfig = &tls.Config{RootCAs: pool, ServerName: "127.0.0.1"}
	s.Inline = []mail.Inline{{CID: "familista-logo", ContentType: "image/png", Data: []byte("x")}}
	if err := s.Send(context.Background(), sample()); err != nil {
		t.Fatal(err)
	}
	if r := <-got; strings.Contains(r.data, "multipart/related") {
		t.Error("related part added though the HTML has no cid reference")
	}
}

func TestSMTPAcceptedMessageIsNotAnErrorWhenQuitFails(t *testing.T) {
	addr, pool, got := fakeSMTPQuit(t, false)
	s := mail.NewResend("re_test_key", "Familista <hola@alvarofernandez.dev>")
	s.Addr = addr
	s.TLSConfig = &tls.Config{RootCAs: pool, ServerName: "127.0.0.1"}
	if err := s.Send(context.Background(), sample()); err != nil {
		t.Fatalf("send after the server accepted DATA: %v", err)
	}
	<-got
}
