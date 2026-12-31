package ui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// ico is the start of an ICO file, enough for http.DetectContentType.
var ico = []byte{0, 0, 1, 0, 1, 0, 16, 16, 0, 0, 1, 0, 32, 0}

func TestSiteIcons(t *testing.T) {
	var asked atomic.Int32
	on := true
	f := NewFavicons(func(_ context.Context, host string) ([]byte, error) {
		asked.Add(1)
		if host == "gone.example" {
			return nil, errors.New("no icon")
		}
		return ico, nil
	}, func(context.Context) bool { return on }, slog.New(slog.DiscardHandler))
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })
	h := SiteIcons(f)(next)
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://wails.localhost"+path, http.NoBody))
		return rec
	}
	for path, want := range map[string]int{
		"/favicons/example.com":      http.StatusOK,
		"/favicons/Example.COM":      http.StatusOK,
		"/favicons/gone.example":     http.StatusNotFound,
		"/favicons/192.168.1.10":     http.StatusNotFound,
		"/favicons/localhost":        http.StatusNotFound,
		"/favicons/example.com:8443": http.StatusNotFound,
		"/favicons/..%2Fexample.com": http.StatusNotFound,
		"/favicons/user@example.com": http.StatusNotFound,
		"/index.html":                http.StatusTeapot,
	} {
		rec := get(path)
		if rec.Code != want {
			t.Errorf("%s: status %d, want %d", path, rec.Code, want)
		}
		if want != http.StatusOK {
			continue
		}
		if !bytes.Equal(rec.Body.Bytes(), ico) {
			t.Errorf("%s: body is not the icon", path)
		}
		if got := rec.Header().Get("Content-Type"); got != "image/x-icon" {
			t.Errorf("%s: Content-Type = %q, want the detected image/x-icon", path, got)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("%s: Cache-Control = %q, want no-store", path, got)
		}
	}
	if n := asked.Load(); n != 2 {
		t.Errorf("fetched %d times, want once for each of the two valid hosts", n)
	}
	on = false
	if rec := get("/favicons/example.com"); rec.Code != http.StatusNotFound {
		t.Errorf("with the setting off: status %d, want 404", rec.Code)
	}
}

func TestFaviconsRetry(t *testing.T) {
	asked := 0
	var data []byte
	err := fmt.Errorf("%w: offline", errTryLater)
	f := NewFavicons(func(context.Context, string) ([]byte, error) {
		asked++
		return data, err
	}, nil, slog.New(slog.DiscardHandler))
	now := time.UnixMilli(1_800_000_000_000)
	f.now = func() time.Time { return now }
	check := func(step string, wantAsked int, want []byte) {
		t.Helper()
		if got := f.icon(t.Context(), "example.com"); !bytes.Equal(got, want) || asked != wantAsked {
			t.Errorf("%s: icon %v after %d fetches, want %v after %d", step, got, asked, want, wantAsked)
		}
	}
	check("offline", 1, nil)
	data, err = ico, nil
	check("too soon", 1, nil)
	now = now.Add(faviconRetry)
	check("back online", 2, ico)
	now = now.Add(faviconRetry)
	check("kept", 2, ico)
}

func TestFaviconsAskOnceWhenThereIsNoIcon(t *testing.T) {
	asked := 0
	f := NewFavicons(func(context.Context, string) ([]byte, error) {
		asked++
		return nil, errors.New("status 404 Not Found")
	}, nil, slog.New(slog.DiscardHandler))
	now := time.UnixMilli(1_800_000_000_000)
	f.now = func() time.Time { return now }
	for range 3 {
		if got := f.icon(t.Context(), "example.com"); got != nil {
			t.Errorf("icon = %v, want none", got)
		}
		now = now.Add(2 * faviconRetry)
	}
	if asked != 1 {
		t.Errorf("fetched %d times, want once", asked)
	}
}

func TestFetchFaviconStatus(t *testing.T) {
	for status, later := range map[int]bool{
		http.StatusNotFound:           false,
		http.StatusForbidden:          false,
		http.StatusTooManyRequests:    true,
		http.StatusBadGateway:         true,
		http.StatusServiceUnavailable: true,
	} {
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
		}))
		_, err := FetchFavicon(srv.Client())(t.Context(), strings.TrimPrefix(srv.URL, "https://"))
		if err == nil || errors.Is(err, errTryLater) != later {
			t.Errorf("status %d: err = %v, want try later %v", status, err, later)
		}
		srv.Close()
	}
}

func TestFetchFaviconTellsLaterFromNoIcon(t *testing.T) {
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	host := strings.TrimPrefix(srv.URL, "https://")
	if _, err := FetchFavicon(srv.Client())(t.Context(), host); err == nil || errors.Is(err, errTryLater) {
		t.Errorf("a 404: err = %v, want one that is not errTryLater", err)
	}
	if _, err := FetchFavicon(PublicClient())(t.Context(), host); err == nil || errors.Is(err, errTryLater) {
		t.Errorf("a local address: err = %v, want one that is not errTryLater", err)
	}
	srv.Close()
	if _, err := FetchFavicon(srv.Client())(t.Context(), host); !errors.Is(err, errTryLater) {
		t.Errorf("a closed server: err = %v, want errTryLater", err)
	}
}

func TestFetchFavicon(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(ico) }))
	defer srv.Close()
	host := strings.TrimPrefix(srv.URL, "https://")
	data, err := FetchFavicon(srv.Client())(t.Context(), host)
	if err != nil || !bytes.Equal(data, ico) {
		t.Fatalf("FetchFavicon = %v, %v; want the icon", data, err)
	}

	page := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("<!doctype html><title>404</title>"))
	}))
	defer page.Close()
	if _, err := FetchFavicon(page.Client())(t.Context(), strings.TrimPrefix(page.URL, "https://")); err == nil {
		t.Error("FetchFavicon took an HTML page for an icon")
	}
}

func TestPublicClientRefusesLocalAddresses(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(ico) }))
	defer srv.Close()
	if _, err := FetchFavicon(
		PublicClient(),
	)(
		t.Context(),
		strings.TrimPrefix(srv.URL, "https://"),
	); !errors.Is(
		err,
		errNotPublic,
	) {
		t.Errorf("fetch from %s: err = %v, want errNotPublic", srv.URL, err)
	}
}

func TestPublic(t *testing.T) {
	for addr, want := range map[string]bool{
		"192.0.2.1":        true,
		"2001:db8::1":      true,
		"127.0.0.1":        false,
		"10.0.0.1":         false,
		"192.168.1.10":     false,
		"100.64.0.1":       false,
		"169.254.169.254":  false,
		"0.0.0.0":          false,
		"::1":              false,
		"fe80::1":          false,
		"fd00::1":          false,
		"::ffff:127.0.0.1": false,
		"224.0.0.1":        false,
	} {
		if got := public(netip.MustParseAddr(addr)); got != want {
			t.Errorf("public(%s) = %v, want %v", addr, got, want)
		}
	}
}
