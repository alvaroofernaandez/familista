// Package listas: link preview.
//
// FetchPreview performs a server-side fetch of a user-supplied URL, so every
// network decision is enforced where it cannot be bypassed: the address policy
// runs in net.Dialer.Control, after DNS resolution and for every connection,
// including redirect hops. A pre-resolve check alone would be open to DNS
// rebinding.
package listas

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"

	"golang.org/x/net/html"
)

// Preview is the metadata shown for a product link.
type Preview struct {
	Title    string
	Image    string
	SiteName string
	URL      string
	// PriceCents is the price the page declares in euros, 0 when it does not.
	PriceCents int64
}

var (
	ErrInvalidURL      = errors.New("listas: invalid preview url")
	ErrBlocked         = errors.New("listas: address not allowed")
	ErrTooManyRedirect = errors.New("listas: too many redirects")
	ErrNotHTML         = errors.New("listas: response is not html")
	ErrStatus          = errors.New("listas: unexpected status")
)

const (
	maxBody        = 2 << 20 // some shops say the price after a megabyte of page
	maxRedirects   = 3
	fetchTimeout   = 5 * time.Second
	maxTitleRunes  = 200
	maxSiteRunes   = 100
	maxImageLength = 2048
	maxImageBytes  = 1 << 20
)

// blockedPrefixes are special-purpose ranges that are not public unicast.
// Loopback, private, link-local, multicast and unspecified are also covered by
// netip predicates in blockedIP; they are repeated here only where the
// predicates do not reach.
var blockedPrefixes = mustPrefixes(
	"0.0.0.0/8",       // "this network"
	"100.64.0.0/10",   // CGNAT
	"192.0.0.0/24",    // IETF protocol assignments
	"192.0.2.0/24",    // TEST-NET-1
	"198.18.0.0/15",   // benchmarking
	"198.51.100.0/24", // TEST-NET-2
	"203.0.113.0/24",  // TEST-NET-3
	"240.0.0.0/4",     // reserved, includes broadcast
	"64:ff9b::/96",    // NAT64: embeds an arbitrary IPv4
	"100::/64",        // discard-only
	"2001:db8::/32",   // documentation
	"2002::/16",       // 6to4: embeds an arbitrary IPv4
)

func mustPrefixes(ss ...string) []netip.Prefix {
	out := make([]netip.Prefix, len(ss))
	for i, s := range ss {
		out[i] = netip.MustParsePrefix(s)
	}
	return out
}

// blockedIP reports whether a destination must never be fetched.
func blockedIP(a netip.Addr) bool {
	a = a.Unmap().WithZone("")
	if !a.IsValid() || a.IsLoopback() || a.IsPrivate() || a.IsUnspecified() ||
		a.IsLinkLocalUnicast() || a.IsLinkLocalMulticast() || a.IsInterfaceLocalMulticast() ||
		a.IsMulticast() {
		return true
	}
	for _, p := range blockedPrefixes {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

// productionAllow admits only public addresses on ports 80 and 443.
func productionAllow(ap netip.AddrPort) bool {
	return (ap.Port() == 80 || ap.Port() == 443) && !blockedIP(ap.Addr())
}

type fetcher struct {
	timeout time.Duration
	client  *http.Client
}

// newFetcher builds a client whose every connection is vetted by allow.
func newFetcher(allow func(netip.AddrPort) bool, timeout time.Duration) *fetcher {
	dialer := &net.Dialer{
		Timeout: timeout,
		Control: func(_, address string, _ syscall.RawConn) error {
			ap, err := netip.ParseAddrPort(address)
			if err != nil || !allow(netip.AddrPortFrom(ap.Addr().Unmap(), ap.Port())) {
				return ErrBlocked
			}
			return nil
		},
	}
	transport := &http.Transport{
		Proxy:                 nil,
		DialContext:           dialer.DialContext,
		DisableKeepAlives:     true,
		TLSHandshakeTimeout:   timeout,
		ResponseHeaderTimeout: timeout,
	}
	client := &http.Client{
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > maxRedirects {
				return ErrTooManyRedirect
			}
			return checkURL(req.URL)
		},
	}
	return &fetcher{timeout: timeout, client: client}
}

// FetchPreview fetches rawURL safely and extracts its preview.
func FetchPreview(ctx context.Context, rawURL string) (Preview, error) {
	return defaultFetcher.fetch(ctx, rawURL)
}

var defaultFetcher = newFetcher(productionAllow, fetchTimeout)

// checkURL applies the checks that do not need the network.
func checkURL(u *url.URL) error {
	if (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return ErrInvalidURL
	}
	return nil
}

// get performs a vetted GET. The caller closes the body and calls cancel.
func (f *fetcher) get(ctx context.Context, rawURL, accept string) (resp *http.Response, cancel context.CancelFunc, err error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %w", ErrInvalidURL, err)
	}
	if err := checkURL(u); err != nil {
		return nil, nil, err
	}
	ctx, cancel = context.WithTimeout(ctx, f.timeout)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		cancel()
		return nil, nil, fmt.Errorf("%w: %w", ErrInvalidURL, err)
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "FamilistaLinkPreview/1.0")
	resp, err = f.client.Do(req)
	if err != nil {
		cancel()
		return nil, nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		resp.Body.Close()
		cancel()
		return nil, nil, fmt.Errorf("%w: %d", ErrStatus, resp.StatusCode)
	}
	return resp, cancel, nil
}

func (f *fetcher) fetch(ctx context.Context, rawURL string) (Preview, error) {
	resp, cancel, err := f.get(ctx, rawURL, "text/html,application/xhtml+xml")
	if err != nil {
		return Preview{}, err
	}
	defer cancel()
	defer resp.Body.Close()
	mt, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil || (mt != "text/html" && mt != "application/xhtml+xml") {
		return Preview{}, ErrNotHTML
	}
	page := &pageReader{r: io.LimitReader(resp.Body, maxBody)}
	p := parsePreview(page, resp.Request.URL)
	if page.err != nil && p == (Preview{}) {
		return p, page.err
	}
	p.URL = resp.Request.URL.String()
	return p, nil
}

// pageReader keeps why a page was cut short: what had arrived still counts.
type pageReader struct {
	r   io.Reader
	err error
}

func (p *pageReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	if err != nil && err != io.EOF {
		p.err = err
	}
	return n, err
}

// parsePreview reads what an HTML document says of its product: the meta tags
// of the head, which win, and the structured data of the whole page. It stops
// at <body> when the head already said everything.
func parsePreview(page io.Reader, base *url.URL) Preview {
	var title, ogTitle, ogImage, twImage, site, price, currency string
	var sold product
	var micro declared
	var microPrices []string
	microCurrency := ""
	inBody := false
	z := html.NewTokenizer(page)
loop:
	for {
		switch z.Next() {
		case html.ErrorToken:
			break loop
		case html.StartTagToken, html.SelfClosingTagToken:
			name, hasAttr := z.TagName()
			tag := string(name)
			attrs := map[string]string{}
			for hasAttr {
				var k, v []byte
				k, v, hasAttr = z.TagAttr()
				attrs[string(k)] = string(v)
			}
			switch attrs["itemprop"] {
			case "price":
				microPrices = append(microPrices, attrs["content"])
			case "priceCurrency":
				if microCurrency == "" || !strings.EqualFold(attrs["content"], "EUR") {
					microCurrency = attrs["content"]
				}
			}
			switch {
			case tag == "body":
				inBody = true
				if ogTitle != "" && ogImage+twImage != "" && euroCents(price, currency) > 0 {
					break loop
				}
			case tag == "script" && strings.EqualFold(attrs["type"], "application/ld+json"):
				if z.Next() == html.TextToken {
					sold.readLD(string(z.Raw()))
				}
			case inBody:
			case tag == "title":
				if title == "" && z.Next() == html.TextToken {
					title = string(z.Text())
				}
			case tag == "meta":
				key := strings.ToLower(attrs["property"])
				if key == "" {
					key = strings.ToLower(attrs["name"])
				}
				set := func(dst *string) {
					if *dst == "" {
						*dst = attrs["content"]
					}
				}
				switch key {
				case "og:title":
					set(&ogTitle)
				case "og:image":
					set(&ogImage)
				case "twitter:image":
					set(&twImage)
				case "og:site_name":
					set(&site)
				case "product:price:amount", "og:price:amount":
					set(&price)
				case "product:price:currency", "og:price:currency":
					set(&currency)
				}
			}
		}
	}
	for _, amount := range microPrices {
		micro.add(euroCents(amount, microCurrency))
	}
	p := Preview{SiteName: clean(site, maxSiteRunes)}
	for _, t := range []string{ogTitle, sold.name, title} {
		if p.Title == "" {
			p.Title = clean(t, maxTitleRunes)
		}
	}
	for _, img := range []string{ogImage, twImage, sold.image} {
		if p.Image == "" {
			p.Image = resolveImage(img, base)
		}
	}
	for _, cents := range []int64{euroCents(price, currency), sold.price.value(), micro.value()} {
		if p.PriceCents == 0 {
			p.PriceCents = cents
		}
	}
	return p
}

var plainPrice = regexp.MustCompile(`^(\d{1,7})(?:[.,](\d{1,2}|\d{2}0{2,}))?$`)

// euroCents reads a declared price; 0 unless it is a plain amount in euros. An
// amount with thousands separators is ambiguous between countries: no price is
// better than a wrong one.
func euroCents(amount, currency string) int64 {
	m := plainPrice.FindStringSubmatch(strings.TrimSpace(amount))
	if m == nil || !strings.EqualFold(strings.TrimSpace(currency), "EUR") {
		return 0
	}
	cents, _ := strconv.ParseInt(m[1]+(m[2] + "00")[:2], 10, 64)
	return cents
}

// clean drops control and format characters, collapses whitespace and trims
// to max runes.
func clean(s string, max int) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case unicode.IsControl(r), unicode.Is(unicode.Cf, r), r == unicode.ReplacementChar:
			return -1
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > max {
		s = strings.TrimSpace(string(r[:max]))
	}
	return s
}

// resolveImage returns an absolute http(s) URL, or "" when raw is unusable.
func resolveImage(raw string, base *url.URL) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > maxImageLength {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	u = base.ResolveReference(u)
	if checkURL(u) != nil {
		return ""
	}
	return u.String()
}

// Image is a downloaded preview image; Type is sniffed from Data.
type Image struct {
	Data []byte
	Type string
}

var (
	ErrNotImage = errors.New("listas: response is not a supported image")
	ErrTooLarge = errors.New("listas: image too large")
)

// FetchImage downloads an image safely.
func FetchImage(ctx context.Context, rawURL string) (Image, error) {
	return defaultFetcher.fetchImage(ctx, rawURL)
}

// imageTypes are the only formats served back, decided by sniffing the bytes.
var imageTypes = map[string]bool{"image/jpeg": true, "image/png": true, "image/gif": true, "image/webp": true}

// fetchImage downloads at most maxImageBytes and accepts only the formats in
// imageTypes. The remote Content-Type is ignored: SVG, HTML and anything else
// that sniffs differently is refused.
func (f *fetcher) fetchImage(ctx context.Context, rawURL string) (Image, error) {
	resp, cancel, err := f.get(ctx, rawURL, "image/jpeg,image/png,image/gif,image/webp")
	if err != nil {
		return Image{}, err
	}
	defer cancel()
	defer resp.Body.Close()
	if resp.ContentLength > maxImageBytes {
		return Image{}, ErrTooLarge
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxImageBytes+1))
	if err != nil {
		return Image{}, err
	}
	if len(data) > maxImageBytes {
		return Image{}, ErrTooLarge
	}
	if t := http.DetectContentType(data); imageTypes[t] {
		return Image{Data: data, Type: t}, nil
	}
	return Image{}, ErrNotImage
}
