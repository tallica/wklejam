package ui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	// SettingSiteIcons turns the fetching of link cards' site icons on or off.
	SettingSiteIcons = "links.siteIcons"
	faviconsPrefix   = "/favicons/"
	faviconMaxBytes  = 256 << 10
	faviconTimeout   = 5 * time.Second
	faviconRetry     = time.Minute // how long a site that was not available is left alone
)

// siteHost is a DNS name with a letter TLD: no IP literal, port or userinfo.
var siteHost = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$`)

// FetchFunc gets the icon a site serves at /favicon.ico.
type FetchFunc func(ctx context.Context, host string) ([]byte, error)

// errTryLater marks a fetch the site never answered, or answered with a passing error.
var errTryLater = errors.New("site not available")

// Favicons fetches each site's icon once while the app runs, when enabled; a
// site that was not available is asked again, faviconRetry later at the soonest.
type Favicons struct {
	fetch   FetchFunc
	enabled func(ctx context.Context) bool
	log     *slog.Logger
	now     func() time.Time

	mu    sync.Mutex
	sites map[string]*favicon
}

type favicon struct {
	mu    sync.Mutex // held while fetching, so that one site is asked once at a time
	done  bool       // the site answered, with an icon or without
	retry time.Time
	data  []byte // nil when the site had none
}

func NewFavicons(fetch FetchFunc, enabled func(ctx context.Context) bool, log *slog.Logger) *Favicons {
	return &Favicons{fetch: fetch, enabled: enabled, log: log, now: time.Now, sites: map[string]*favicon{}}
}

func (f *Favicons) icon(ctx context.Context, host string) []byte {
	f.mu.Lock()
	site, ok := f.sites[host]
	if !ok {
		site = &favicon{}
		f.sites[host] = site
	}
	f.mu.Unlock()
	site.mu.Lock()
	defer site.mu.Unlock()
	if site.done || f.now().Before(site.retry) {
		return site.data
	}
	// Detached, so a card scrolled away mid-fetch does not cache a failure.
	data, err := f.fetch(context.WithoutCancel(ctx), host)
	if err != nil {
		f.log.Debug("fetch site icon", "host", host, "err", err)
	}
	site.data = data
	site.done = !errors.Is(err, errTryLater)
	site.retry = f.now().Add(faviconRetry)
	return site.data
}

// SiteIcons serves /favicons/<host>, a 404 when the setting is off.
func SiteIcons(f *Favicons) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			host, ok := strings.CutPrefix(r.URL.Path, faviconsPrefix)
			if !ok {
				next.ServeHTTP(w, r)
				return
			}
			host = strings.ToLower(host)
			if !siteHost.MatchString(host) || !f.enabled(r.Context()) {
				http.NotFound(w, r)
				return
			}
			data := f.icon(r.Context(), host)
			if data == nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", http.DetectContentType(data))
			w.Header().Set("Cache-Control", "no-store")
			http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
		})
	}
}

// FetchFavicon gets https://<host>/favicon.ico with client, if it is an image.
func FetchFavicon(client *http.Client) FetchFunc {
	return func(ctx context.Context, host string) ([]byte, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+host+"/favicon.ico", http.NoBody)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", "wklejam")
		req.Header.Set("Accept", "image/*")
		resp, err := client.Do(req)
		if errors.Is(err, errNotPublic) {
			return nil, err
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %w", errTryLater, err)
		}
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= http.StatusInternalServerError {
			return nil, fmt.Errorf("%w: status %s", errTryLater, resp.Status)
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("status %s", resp.Status)
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, faviconMaxBytes+1))
		if err != nil {
			return nil, fmt.Errorf("%w: %w", errTryLater, err)
		}
		if len(data) > faviconMaxBytes {
			return nil, errors.New("icon too large")
		}
		if ct := http.DetectContentType(data); !strings.HasPrefix(ct, "image/") {
			return nil, fmt.Errorf("not an image: %s", ct)
		}
		return data, nil
	}
}

var errNotPublic = errors.New("not a public address")

// PublicClient is an HTTPS client that only connects to public addresses,
// checked after DNS resolution so a name cannot point it at the local network.
func PublicClient() *http.Client {
	dialer := &net.Dialer{
		Timeout: faviconTimeout,
		Control: func(_, address string, _ syscall.RawConn) error {
			ap, err := netip.ParseAddrPort(address)
			if err != nil || !public(ap.Addr()) {
				return errNotPublic
			}
			return nil
		},
	}
	return &http.Client{
		Timeout: faviconTimeout,
		Transport: &http.Transport{
			Proxy:               nil, // a proxy would dial on the client's behalf, past the check
			DialContext:         dialer.DialContext,
			TLSHandshakeTimeout: faviconTimeout,
			IdleConnTimeout:     faviconTimeout,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if req.URL.Scheme != "https" || len(via) >= 3 {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}
}

var sharedAddressSpace = netip.MustParsePrefix("100.64.0.0/10")

func public(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsGlobalUnicast() && !ip.IsPrivate() && !sharedAddressSpace.Contains(ip)
}
