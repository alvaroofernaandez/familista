// Package mail delivers rendered emails: over SMTP (Resend) in production and
// to a log in development.
package mail

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	netmail "net/mail"
	"net/smtp"
	"net/textproto"
	"strings"
	"sync"
	"time"
)

// ErrInvalidMessage reports a message that cannot be sent safely: a bad
// address or a header value with line breaks.
var ErrInvalidMessage = errors.New("mail: invalid message")

// Message is one email ready to send.
type Message struct {
	To      string
	Subject string
	Text    string
	HTML    string // optional
}

// Sender delivers messages. The one interface of D19: SMTP and Log.
type Sender interface {
	Send(ctx context.Context, m Message) error
}

// Inline is an image embedded in the message and referenced from the HTML as
// cid:<CID>. Mail clients show it without fetching anything, so it works behind
// any firewall or login (preprod sits behind Cloudflare Access).
type Inline struct {
	CID         string // Content-ID without angle brackets, e.g. "familista-logo"
	ContentType string // image/png: Gmail and Outlook do not render SVG
	Data        []byte
}

// SMTP sends through an SMTP server over implicit TLS with AUTH PLAIN.
type SMTP struct {
	Addr      string
	Username  string
	Password  string
	From      string // "Name <address>"
	TLSConfig *tls.Config
	Timeout   time.Duration
	// Inline images attached to every HTML message that references them.
	Inline []Inline
}

// NewResend returns an SMTP sender for Resend (smtp.resend.com:465).
func NewResend(apiKey, from string) *SMTP {
	return &SMTP{Addr: "smtp.resend.com:465", Username: "resend", Password: apiKey, From: from, Timeout: 20 * time.Second}
}

// Send delivers m. The whole SMTP session is bounded by ctx and s.Timeout.
func (s *SMTP) Send(ctx context.Context, m Message) error {
	from, err := netmail.ParseAddress(s.From)
	if err != nil {
		return fmt.Errorf("%w: from: %v", ErrInvalidMessage, err)
	}
	to, err := validate(m)
	if err != nil {
		return err
	}
	body, err := compose(from, to, m, s.Inline, time.Now())
	if err != nil {
		return err
	}

	host, _, err := net.SplitHostPort(s.Addr)
	if err != nil {
		return err
	}
	if s.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, s.Timeout)
		defer cancel()
	}
	cfg := s.TLSConfig
	if cfg == nil {
		cfg = &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}
	}
	conn, err := (&tls.Dialer{Config: cfg}).DialContext(ctx, "tcp", s.Addr)
	if err != nil {
		return fmt.Errorf("mail: dial: %w", err)
	}
	if deadline, ok := ctx.Deadline(); ok {
		conn.SetDeadline(deadline)
	}
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		return fmt.Errorf("mail: greeting: %w", err)
	}
	defer c.Close()
	if err := c.Auth(smtp.PlainAuth("", s.Username, s.Password, host)); err != nil {
		return fmt.Errorf("mail: auth: %w", err)
	}
	if err := c.Mail(from.Address); err != nil {
		return fmt.Errorf("mail: from: %w", err)
	}
	if err := c.Rcpt(to.Address); err != nil {
		return fmt.Errorf("mail: rcpt: %w", err)
	}
	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("mail: data: %w", err)
	}
	if _, err := w.Write(body); err != nil {
		return fmt.Errorf("mail: write: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("mail: data end: %w", err)
	}
	// The server already accepted the message: a failed QUIT must not make the caller retry.
	_ = c.Quit()
	return nil
}

// validate rejects header injection and returns the parsed recipient.
func validate(m Message) (*netmail.Address, error) {
	if strings.ContainsAny(m.To, "\r\n") || strings.ContainsAny(m.Subject, "\r\n") {
		return nil, fmt.Errorf("%w: line break in header", ErrInvalidMessage)
	}
	to, err := netmail.ParseAddress(m.To)
	if err != nil {
		return nil, fmt.Errorf("%w: to: %v", ErrInvalidMessage, err)
	}
	return to, nil
}

// compose builds the RFC 5322 message: multipart/alternative when HTML is set,
// quoted-printable UTF-8 parts, CRLF line endings. Inline images the HTML
// references as cid: travel with it in a multipart/related part.
func compose(from, to *netmail.Address, m Message, inline []Inline, now time.Time) ([]byte, error) {
	var b bytes.Buffer
	id := make([]byte, 16)
	rand.Read(id)
	domain := from.Address[strings.LastIndexByte(from.Address, '@')+1:]

	header := func(k, v string) { fmt.Fprintf(&b, "%s: %s\r\n", k, v) }
	header("From", from.String())
	header("To", to.String())
	header("Subject", mime.QEncoding.Encode("utf-8", m.Subject))
	header("Date", now.Format(time.RFC1123Z))
	header("Message-ID", "<"+hex.EncodeToString(id)+"@"+domain+">")
	header("MIME-Version", "1.0")

	if m.HTML == "" {
		header("Content-Type", "text/plain; charset=utf-8")
		header("Content-Transfer-Encoding", "quoted-printable")
		b.WriteString("\r\n")
		return b.Bytes(), writeQP(&b, m.Text)
	}
	mw := multipart.NewWriter(&b)
	header("Content-Type", "multipart/alternative; boundary="+mw.Boundary())
	b.WriteString("\r\n")
	if err := writeTextPart(mw, "text/plain", m.Text); err != nil {
		return nil, err
	}
	if used := referenced(inline, m.HTML); len(used) > 0 {
		if err := writeRelated(mw, m.HTML, used); err != nil {
			return nil, err
		}
	} else if err := writeTextPart(mw, "text/html", m.HTML); err != nil {
		return nil, err
	}
	if err := mw.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func writeTextPart(mw *multipart.Writer, ct, body string) error {
	w, err := mw.CreatePart(textproto.MIMEHeader{
		"Content-Type":              {ct + "; charset=utf-8"},
		"Content-Transfer-Encoding": {"quoted-printable"},
	})
	if err != nil {
		return err
	}
	return writeQP(w, body)
}

// referenced keeps the inline images the HTML points at with cid:.
func referenced(inline []Inline, html string) []Inline {
	var used []Inline
	for _, in := range inline {
		if strings.Contains(html, "cid:"+in.CID) {
			used = append(used, in)
		}
	}
	return used
}

// writeRelated writes the HTML and its images as one multipart/related part.
func writeRelated(parent *multipart.Writer, html string, images []Inline) error {
	var buf bytes.Buffer
	rw := multipart.NewWriter(&buf)
	if err := writeTextPart(rw, "text/html", html); err != nil {
		return err
	}
	for _, in := range images {
		w, err := rw.CreatePart(textproto.MIMEHeader{
			"Content-Type":              {in.ContentType},
			"Content-Transfer-Encoding": {"base64"},
			"Content-Id":                {"<" + in.CID + ">"},
			"Content-Disposition":       {"inline"},
		})
		if err != nil {
			return err
		}
		if err := writeBase64(w, in.Data); err != nil {
			return err
		}
	}
	if err := rw.Close(); err != nil {
		return err
	}
	w, err := parent.CreatePart(textproto.MIMEHeader{"Content-Type": {"multipart/related; type=\"text/html\"; boundary=" + rw.Boundary()}})
	if err != nil {
		return err
	}
	_, err = w.Write(buf.Bytes())
	return err
}

// writeBase64 writes data as base64 in 76-column lines.
func writeBase64(w io.Writer, data []byte) error {
	enc := base64.StdEncoding.EncodeToString(data)
	for len(enc) > 76 {
		if _, err := io.WriteString(w, enc[:76]+"\r\n"); err != nil {
			return err
		}
		enc = enc[76:]
	}
	_, err := io.WriteString(w, enc+"\r\n")
	return err
}

func writeQP(w io.Writer, s string) error {
	qp := quotedprintable.NewWriter(w)
	if _, err := io.WriteString(qp, strings.ReplaceAll(s, "\n", "\r\n")); err != nil {
		return err
	}
	return qp.Close()
}

// Log writes messages to w instead of sending them (development only: the
// output contains sign-in links and codes).
type Log struct {
	mu sync.Mutex
	w  io.Writer
}

// NewLog returns a sender that prints every message to w.
func NewLog(w io.Writer) *Log { return &Log{w: w} }

// Send prints recipient, subject and the plain text body.
func (l *Log) Send(_ context.Context, m Message) error {
	if _, err := validate(m); err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	_, err := fmt.Fprintf(l.w, "----- mail (dev, not sent) -----\nTo: %s\nSubject: %s\n\n%s\n--------------------------------\n",
		m.To, m.Subject, strings.TrimRight(m.Text, "\n"))
	return err
}
