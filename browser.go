package conply

import (
	"crypto/tls"
	"fmt"
	"math/rand"
	"net/http"
	"net/url"
	"time"
)

// DefaultBrowserUA is a realistic desktop browser User-Agent string. Sites
// protected by a user-agent based Cloudflare Managed Challenge (for example
// www.rockradio.com) serve a 403 challenge to bare Go clients and a normal
// page to a browser-like client.
const DefaultBrowserUA = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/145.0.0.0 Safari/537.36"

// BrowserUserAgents is a pool of current browser User-Agents. AudioAddict serves
// playable track assets only for recent browser versions; older versions get a
// degraded (asset-less) tracklist, so this pool must be kept up to date.
var BrowserUserAgents = []string{
	DefaultBrowserUA,
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/145.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/145.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/144.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/144.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/145.0.0.0 Safari/537.36 Edg/145.0.0.0",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:145.0) Gecko/20100101 Firefox/145.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.5 Safari/605.1.15",
}

var (
	browserPlatforms = []string{
		"Windows NT 10.0; Win64; x64",
		"Windows NT 10.0; WOW64",
		"Macintosh; Intel Mac OS X 10_15_7",
		"Macintosh; Intel Mac OS X 14_6_1",
		"Macintosh; Intel Mac OS X 15_1",
		"X11; Linux x86_64",
		"X11; Ubuntu; Linux x86_64",
		"X11; Fedora; Linux x86_64",
	}
	browserVersions = []string{"143", "144", "145"}
)

func RandomBrowserUA(exclude map[string]bool) string {
	candidates := make([]string, 0, len(browserPlatforms)*len(browserVersions))
	for _, platform := range browserPlatforms {
		for _, version := range browserVersions {
			ua := fmt.Sprintf("Mozilla/5.0 (%s) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/%s.0.0.0 Safari/537.36", platform, version)
			if !exclude[ua] {
				candidates = append(candidates, ua)
			}
		}
	}
	if len(candidates) == 0 {
		return DefaultBrowserUA
	}
	return candidates[rand.Intn(len(candidates))]
}

const (
	browserAccept         = "text/html,application/xhtml+xml,application/xml;q=0.9,application/json;q=0.8,*/*;q=0.7"
	browserAcceptLanguage = "en-US,en;q=0.9"
)

// browserTransport injects browser-like headers into every outgoing request
// unless the caller has already set the header explicitly.
type browserTransport struct {
	rt http.RoundTripper
	ua string
}

func (t *browserTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", t.ua)
	}
	if req.Header.Get("Accept") == "" {
		req.Header.Set("Accept", browserAccept)
	}
	if req.Header.Get("Accept-Language") == "" {
		req.Header.Set("Accept-Language", browserAcceptLanguage)
	}
	return t.rt.RoundTrip(req)
}

// NewBrowserClient returns an *http.Client that mimics a browser well enough to
// pass a user-agent based Cloudflare Managed Challenge. An empty ua falls back
// to DefaultBrowserUA. Accept-Encoding is deliberately left untouched so that
// Go's transparent gzip handling keeps working.
func NewBrowserClient(ua, proxy string) *http.Client {
	if ua == "" {
		ua = DefaultBrowserUA
	}

	var transport = http.DefaultTransport

	if len(proxy) > 0 {
		proxyURL, err := url.Parse(proxy)
		if err != nil {
			panic(err)
		}

		transport = &http.Transport{
			Proxy:           http.ProxyURL(proxyURL),
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
	} else {
		if t, ok := http.DefaultTransport.(*http.Transport); ok {
			transport = t.Clone()
		}
	}

	return &http.Client{
		Timeout:   30 * time.Second,
		Transport: &browserTransport{rt: transport, ua: ua},
	}
}
