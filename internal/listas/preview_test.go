package listas

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"testing"
	"time"
)

// loopbackOK lets httptest servers (on loopback) through while keeping every
// other address under the production IP policy.
func loopbackOK(ap netip.AddrPort) bool {
	return ap.Addr().IsLoopback() || !blockedIP(ap.Addr())
}

func testFetcher() *fetcher { return newFetcher(loopbackOK, 5*time.Second) }

func serveHTML(srv *httptest.Server, body string) {
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, body)
	})
}

func TestBlockedIP(t *testing.T) {
	blocked := []string{
		"127.0.0.1", "127.1.2.3", "::1", "10.0.0.1", "172.16.0.1", "172.31.255.255",
		"192.168.1.1", "169.254.169.254", "169.254.0.1", "0.0.0.0", "::",
		"224.0.0.1", "239.255.255.250", "ff02::1", "100.64.0.1", "100.127.255.255",
		"fc00::1", "fd12:3456::1", "fe80::1", "::ffff:127.0.0.1", "::ffff:10.0.0.1",
		"::ffff:169.254.169.254", "255.255.255.255", "192.0.0.1", "198.18.0.1",
		"64:ff9b::7f00:1", "2002:7f00:1::1",
	}
	for _, s := range blocked {
		if !blockedIP(netip.MustParseAddr(s)) {
			t.Errorf("%s must be blocked", s)
		}
	}
	public := []string{"8.8.8.8", "93.184.216.34", "100.63.255.255", "100.128.0.1", "172.32.0.1", "2606:4700:4700::1111"}
	for _, s := range public {
		if blockedIP(netip.MustParseAddr(s)) {
			t.Errorf("%s must be allowed", s)
		}
	}
}

func TestProductionPolicyPorts(t *testing.T) {
	if productionAllow(netip.MustParseAddrPort("8.8.8.8:8080")) {
		t.Error("port 8080 must be blocked")
	}
	if productionAllow(netip.MustParseAddrPort("127.0.0.1:80")) {
		t.Error("loopback must be blocked")
	}
	if !productionAllow(netip.MustParseAddrPort("8.8.8.8:443")) || !productionAllow(netip.MustParseAddrPort("8.8.8.8:80")) {
		t.Error("ports 80 and 443 must be allowed")
	}
}

func TestProductionFetchBlocksLoopback(t *testing.T) {
	srv := httptest.NewServer(nil)
	defer srv.Close()
	serveHTML(srv, "<title>x</title>")
	_, err := FetchPreview(context.Background(), srv.URL)
	if !errors.Is(err, ErrBlocked) {
		t.Fatalf("loopback server: got %v, want ErrBlocked", err)
	}
}

func TestInvalidURLs(t *testing.T) {
	for _, u := range []string{
		"", "ftp://example.com/", "file:///etc/passwd", "javascript:alert(1)",
		"http://user:pw@example.com/", "http://user@example.com/", "//example.com", "http:///x", "example.com",
	} {
		_, err := testFetcher().fetch(context.Background(), u)
		if !errors.Is(err, ErrInvalidURL) {
			t.Errorf("%q: got %v, want ErrInvalidURL", u, err)
		}
	}
}

func TestHappyPathWithRelativeImage(t *testing.T) {
	srv := httptest.NewServer(nil)
	defer srv.Close()
	serveHTML(srv, `<html><head><title>Plain title</title>
<meta property="og:title" content="  OG   Title&#10;"><meta property="og:image" content="/img/a.png">
<meta property="og:site_name" content="Shop"></head><body></body></html>`)
	p, err := testFetcher().fetch(context.Background(), srv.URL+"/p/1")
	if err != nil {
		t.Fatal(err)
	}
	want := Preview{Title: "OG Title", Image: srv.URL + "/img/a.png", SiteName: "Shop", URL: srv.URL + "/p/1"}
	if p != want {
		t.Fatalf("got %+v want %+v", p, want)
	}
}

func TestFallbacksTitleAndTwitterImage(t *testing.T) {
	srv := httptest.NewServer(nil)
	defer srv.Close()
	serveHTML(srv, `<head><title>Just title</title><meta name="twitter:image" content="pic.jpg"></head>`)
	p, err := testFetcher().fetch(context.Background(), srv.URL+"/a/b")
	if err != nil {
		t.Fatal(err)
	}
	if p.Title != "Just title" || p.Image != srv.URL+"/a/pic.jpg" {
		t.Fatalf("got %+v", p)
	}
}

func TestPriceOnlyInEuros(t *testing.T) {
	for _, tc := range []struct {
		amount, currency string
		want             int64
	}{
		{"64.90", "EUR", 6490}, {"64,9", "eur", 6490}, {"1299", "EUR", 129900}, {" 5.00 ", "EUR", 500},
		{"64.90", "USD", 0}, {"64.90", "", 0}, {"1.299,00", "EUR", 0}, {"-3", "EUR", 0}, {"gratis", "EUR", 0}, {"0", "EUR", 0},
	} {
		for _, prefix := range []string{"product:price", "og:price"} {
			p := parsePreview(strings.NewReader(`<meta property="`+prefix+`:amount" content="`+tc.amount+`"><meta property="`+prefix+`:currency" content="`+tc.currency+`">`), &url.URL{})
			if p.PriceCents != tc.want {
				t.Errorf("%s %q %q = %d, want %d", prefix, tc.amount, tc.currency, p.PriceCents, tc.want)
			}
		}
	}
}

func TestPriceFromStructuredData(t *testing.T) {
	ld := func(json string) string {
		return `<title>T</title><body><script type="application/ld+json">` + json + `</script>`
	}
	for name, tc := range map[string]struct {
		page string
		want int64
	}{
		"offer":                 {ld(`{"@type":"Product","name":"N","offers":{"@type":"Offer","price":"84.99","priceCurrency":"EUR"}}`), 8499},
		"number":                {ld(`{"@type":"Product","offers":{"price":24.95,"priceCurrency":"EUR"}}`), 2495},
		"six decimals":          {ld(`{"@type":"Product","offers":{"price":"29.990000","priceCurrency":"EUR"}}`), 2999},
		"thousands are unclear": {ld(`{"@type":"Product","offers":{"price":"1.000","priceCurrency":"EUR"}}`), 0},
		"book, odd capitals":    {ld(`[{"@type":"Book","workExample":[{"@type":["Product","Book"],"offers":[{"Price":"23.65","priceCurrency":"EUR"}]}]},{"@type":"BreadcrumbList"}]`), 2365},
		"inside an action":      {ld(`{"@type":"BuyAction","object":{"@type":"Product","offers":{"price":99,"priceCurrency":"EUR","addOn":[{"price":5,"priceCurrency":"EUR"}]}}}`), 9900},
		"inside a graph":        {ld(`{"@graph":[{"@type":"WebPage"},{"@type":"Product","offers":[{"priceSpecification":[{"price":"19.90","priceCurrency":"EUR"}]}]}]}`), 1990},
		"raw line breaks":       {ld("{\"@type\":\"Product\",\"description\":\"a\nb\tc\",\"offers\":{\"price\":\"16\",\"priceCurrency\":\"EUR\"}}"), 1600},
		"without tax":           {ld(`{"@type":"Product","offers":{"priceSpecification":{"price":"10","priceCurrency":"EUR","valueAddedTaxIncluded":false}}}`), 0},
		"other money":           {ld(`{"@type":"Product","offers":{"price":"84.99","priceCurrency":"USD"}}`), 0},
		"from a price up":       {ld(`{"@type":"Product","offers":{"@type":"AggregateOffer","lowPrice":"10","highPrice":"30","priceCurrency":"EUR"}}`), 0},
		"one price for all":     {ld(`{"@type":"Product","offers":{"@type":"AggregateOffer","lowPrice":"10","highPrice":"10","priceCurrency":"EUR"}}`), 1000},
		"offers disagree":       {ld(`{"@type":"Product","offers":[{"price":"10","priceCurrency":"EUR"},{"price":"12","priceCurrency":"EUR"}]}`), 0},
		"products disagree":     {ld(`{"@type":"Product","offers":{"price":"10","priceCurrency":"EUR"}}`) + `<script type="application/ld+json">{"@type":"Product","offers":{"price":"12","priceCurrency":"EUR"}}</script>`, 0},
		"not a product":         {ld(`{"@type":"Event","offers":{"price":"10","priceCurrency":"EUR"}}`), 0},
		"broken":                {ld(`{"@type":"Product",`), 0},
		"microdata":             {`<body><span itemprop="price" content="29.99">29,99 €</span><meta itemprop="priceCurrency" content="EUR">`, 2999},
		"microdata disagrees":   {`<body><meta itemprop="priceCurrency" content="EUR"><meta itemprop="price" content="29.99"><meta itemprop="price" content="9.99">`, 0},
		"microdata other money": {`<body><meta itemprop="priceCurrency" content="GBP"><meta itemprop="price" content="29.99">`, 0},
		"the tags win":          {`<meta property="product:price:amount" content="5"><meta property="product:price:currency" content="EUR">` + ld(`{"@type":"Product","offers":{"price":"84.99","priceCurrency":"EUR"}}`), 500},
	} {
		if p := parsePreview(strings.NewReader(tc.page), &url.URL{}); p.PriceCents != tc.want {
			t.Errorf("%s = %d, want %d", name, p.PriceCents, tc.want)
		}
	}
}

func TestNameAndPhotoFromStructuredData(t *testing.T) {
	base, _ := url.Parse("https://shop.test/p/1")
	for image, want := range map[string]string{
		`"/a.jpg"`:                    "https://shop.test/a.jpg",
		`["https://cdn.test/b.jpg"]`:  "https://cdn.test/b.jpg",
		`{"contentUrl":"/c.jpg"}`:     "https://shop.test/c.jpg",
		`[{"url":"/d.jpg"},"/e.jpg"]`: "https://shop.test/d.jpg",
		`"javascript:alert(1)"`:       "",
	} {
		ld := `<script type="application/ld+json">{"@type":"Product","name":" La  bici &amp; yo","image":` + image + `}</script>`
		if p := parsePreview(strings.NewReader("<title>La bici | Tienda</title><body>"+ld), base); p.Title != "La bici & yo" || p.Image != want {
			t.Errorf("image %s: got %+v, want image %q", image, p, want)
		}
		p := parsePreview(strings.NewReader(`<meta property="og:title" content="OG"><meta property="og:image" content="/og.jpg"><body>`+ld), base)
		if p.Title != "OG" || p.Image != "https://shop.test/og.jpg" {
			t.Errorf("the tags of the page do not win: %+v", p)
		}
	}
}

func TestReadsNoFurtherThanNeeded(t *testing.T) {
	head := `<meta property="og:title" content="N"><meta property="og:image" content="/i.png">`
	price := `<meta property="product:price:amount" content="5"><meta property="product:price:currency" content="EUR">`
	for name, tc := range map[string]struct {
		head  string
		whole bool
	}{"all in the head": {head + price, false}, "no price yet": {head, true}} {
		page := strings.NewReader(tc.head + "<body>" + strings.Repeat("<p>x</p>", 20000))
		parsePreview(page, &url.URL{})
		if whole := page.Len() == 0; whole != tc.whole {
			t.Errorf("%s: read the whole page = %v, want %v", name, whole, tc.whole)
		}
	}
}

// A shop that stops answering halfway still leaves what it already said.
func TestKeepsWhatArrivedBeforeTheTimeout(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(nil)
	defer srv.Close()
	defer close(release)
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, "<title>Half</title><body>")
		w.(http.Flusher).Flush()
		select {
		case <-release:
		case <-r.Context().Done():
		}
	})
	p, err := newFetcher(loopbackOK, 200*time.Millisecond).fetch(context.Background(), srv.URL)
	if err != nil || p.Title != "Half" {
		t.Fatalf("got %+v, %v", p, err)
	}
}

func TestNonHTTPImageDropped(t *testing.T) {
	for _, img := range []string{"javascript:alert(1)", "data:image/png;base64,AAAA", "ftp://x/y.png", "file:///etc/passwd"} {
		srv := httptest.NewServer(nil)
		serveHTML(srv, `<title>t</title><meta property="og:image" content="`+img+`">`)
		p, err := testFetcher().fetch(context.Background(), srv.URL)
		srv.Close()
		if err != nil {
			t.Fatal(err)
		}
		if p.Image != "" {
			t.Errorf("%q kept as image %q", img, p.Image)
		}
	}
}

func TestSanitizesAndTrimsTitle(t *testing.T) {
	srv := httptest.NewServer(nil)
	defer srv.Close()
	serveHTML(srv, "<title>a\x00b\x1b[31m‮c"+strings.Repeat("z", 500)+"</title>")
	p, err := testFetcher().fetch(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if len([]rune(p.Title)) > 200 {
		t.Errorf("title not trimmed: %d runes", len([]rune(p.Title)))
	}
	for _, r := range p.Title {
		if r < 0x20 || r == 0x7f || r == 0x202e {
			t.Errorf("control char %U left in title", r)
		}
	}
	if !strings.HasPrefix(p.Title, "ab[31mc") {
		t.Errorf("unexpected title start %q", p.Title)
	}
}

func TestRedirectToPrivateIPBlocked(t *testing.T) {
	for _, target := range []string{"http://169.254.169.254/latest/meta-data/", "http://10.0.0.1/", "http://[::ffff:10.0.0.1]/", "http://100.64.0.1/"} {
		srv := httptest.NewServer(nil)
		srv.Config.Handler = http.RedirectHandler(target, http.StatusFound)
		_, err := testFetcher().fetch(context.Background(), srv.URL)
		srv.Close()
		if !errors.Is(err, ErrBlocked) {
			t.Errorf("redirect to %s: got %v, want ErrBlocked", target, err)
		}
	}
}

func TestRedirectToBadSchemeRejected(t *testing.T) {
	srv := httptest.NewServer(nil)
	defer srv.Close()
	srv.Config.Handler = http.RedirectHandler("ftp://example.com/x", http.StatusFound)
	_, err := testFetcher().fetch(context.Background(), srv.URL)
	if !errors.Is(err, ErrInvalidURL) {
		t.Fatalf("got %v, want ErrInvalidURL", err)
	}
}

func TestRedirectLimit(t *testing.T) {
	for _, tc := range []struct {
		hops int
		ok   bool
	}{{3, true}, {4, false}} {
		srv := httptest.NewServer(nil)
		srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var n int
			fmt.Sscanf(r.URL.Path, "/%d", &n)
			if n < tc.hops {
				http.Redirect(w, r, fmt.Sprintf("/%d", n+1), http.StatusFound)
				return
			}
			w.Header().Set("Content-Type", "text/html")
			fmt.Fprint(w, "<title>end</title>")
		})
		p, err := testFetcher().fetch(context.Background(), srv.URL+"/0")
		srv.Close()
		if tc.ok && (err != nil || p.Title != "end" || !strings.HasSuffix(p.URL, fmt.Sprintf("/%d", tc.hops))) {
			t.Errorf("%d hops: got %+v, %v", tc.hops, p, err)
		}
		if !tc.ok && !errors.Is(err, ErrTooManyRedirect) {
			t.Errorf("%d hops: got %v, want ErrTooManyRedirect", tc.hops, err)
		}
	}
}

func TestReadCap(t *testing.T) {
	srv := httptest.NewServer(nil)
	defer srv.Close()
	serveHTML(srv, "<head><!--"+strings.Repeat("x", maxBody+10)+"--><title>late</title></head>")
	p, err := testFetcher().fetch(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if p.Title != "" {
		t.Fatalf("read beyond cap: title %q", p.Title)
	}
}

func TestNonHTMLRejected(t *testing.T) {
	srv := httptest.NewServer(nil)
	defer srv.Close()
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `<title>x</title>`)
	})
	if _, err := testFetcher().fetch(context.Background(), srv.URL); !errors.Is(err, ErrNotHTML) {
		t.Fatalf("got %v, want ErrNotHTML", err)
	}
}

func TestBadStatus(t *testing.T) {
	srv := httptest.NewServer(nil)
	defer srv.Close()
	srv.Config.Handler = http.NotFoundHandler()
	if _, err := testFetcher().fetch(context.Background(), srv.URL); !errors.Is(err, ErrStatus) {
		t.Fatalf("got %v, want ErrStatus", err)
	}
}

func TestTimeout(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(nil)
	defer srv.Close()
	defer close(release)
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	})
	f := newFetcher(loopbackOK, 50*time.Millisecond)
	_, err := f.fetch(context.Background(), srv.URL)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want deadline exceeded", err)
	}
}

var (
	pngBytes  = append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 64)...)
	gifBytes  = append([]byte("GIF89a"), make([]byte, 64)...)
	jpegBytes = append([]byte("\xff\xd8\xff\xe0"), make([]byte, 64)...)
	webpBytes = append([]byte("RIFF\x40\x00\x00\x00WEBPVP8 "), make([]byte, 64)...)
)

func serveImage(srv *httptest.Server, ctype string, body []byte) {
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", ctype)
		w.Write(body)
	})
}

func TestFetchImageSniffsTheBytes(t *testing.T) {
	cases := map[string][]byte{"image/png": pngBytes, "image/gif": gifBytes, "image/jpeg": jpegBytes, "image/webp": webpBytes}
	for want, body := range cases {
		srv := httptest.NewServer(nil)
		// The remote Content-Type lies; only the bytes count.
		serveImage(srv, "text/plain", body)
		img, err := testFetcher().fetchImage(context.Background(), srv.URL)
		srv.Close()
		if err != nil || img.Type != want || len(img.Data) != len(body) {
			t.Errorf("%s: got type=%q len=%d err=%v", want, img.Type, len(img.Data), err)
		}
	}
}

func TestFetchImageRejectsOtherTypes(t *testing.T) {
	bodies := map[string]string{
		"svg":  `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`,
		"xml":  `<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg"/>`,
		"html": `<html><script>alert(1)</script></html>`,
		"text": "hello",
		"pdf":  "%PDF-1.4 ....",
	}
	for name, body := range bodies {
		srv := httptest.NewServer(nil)
		serveImage(srv, "image/png", []byte(body)) // claims PNG, is not
		_, err := testFetcher().fetchImage(context.Background(), srv.URL)
		srv.Close()
		if !errors.Is(err, ErrNotImage) {
			t.Errorf("%s: got %v, want ErrNotImage", name, err)
		}
	}
}

func TestFetchImageSizeCap(t *testing.T) {
	big := append(append([]byte{}, pngBytes...), make([]byte, maxImageBytes)...)
	srv := httptest.NewServer(nil)
	defer srv.Close()
	serveImage(srv, "image/png", big)
	if _, err := testFetcher().fetchImage(context.Background(), srv.URL); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("oversize: got %v, want ErrTooLarge", err)
	}
	ok := append(append([]byte{}, pngBytes...), make([]byte, maxImageBytes-len(pngBytes))...)
	serveImage(srv, "image/png", ok)
	if _, err := testFetcher().fetchImage(context.Background(), srv.URL); err != nil {
		t.Fatalf("exactly at the cap: %v", err)
	}
}

func TestFetchImageStatusAndRedirects(t *testing.T) {
	srv := httptest.NewServer(nil)
	defer srv.Close()
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/loop" {
			http.Redirect(w, r, "/loop", http.StatusFound)
			return
		}
		http.NotFound(w, r)
	})
	if _, err := testFetcher().fetchImage(context.Background(), srv.URL+"/x"); !errors.Is(err, ErrStatus) {
		t.Errorf("404: got %v, want ErrStatus", err)
	}
	if _, err := testFetcher().fetchImage(context.Background(), srv.URL+"/loop"); !errors.Is(err, ErrTooManyRedirect) {
		t.Errorf("loop: got %v, want ErrTooManyRedirect", err)
	}
}

func TestProductionImageFetchBlocksPrivateWithoutConnecting(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Write(pngBytes)
	}))
	defer srv.Close()
	if _, err := FetchImage(context.Background(), srv.URL); !errors.Is(err, ErrBlocked) {
		t.Fatalf("got %v, want ErrBlocked", err)
	}
	if hits != 0 {
		t.Errorf("server was contacted %d times", hits)
	}
	for _, u := range []string{"http://169.254.169.254/latest", "http://[::1]/x", "http://10.0.0.1/x", "http://8.8.8.8:8080/x", "file:///etc/passwd"} {
		if _, err := FetchImage(context.Background(), u); err == nil {
			t.Errorf("%s must be refused", u)
		}
	}
}
