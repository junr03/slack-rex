package slack

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func TestDownloadNeverSendsCredentialsInTheClear(t *testing.T) {
	const secret = "xoxc-secret"
	var hops []*http.Request
	redirect := ""
	c := NewClient("T1", secret, "xoxd-secret")
	c.SetHTTPClient(&http.Client{Transport: handlerRoundTripper{h: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hops = append(hops, r)
		if len(hops) == 1 && redirect != "" {
			w.Header().Set("Location", redirect)
			w.WriteHeader(http.StatusFound)
			return
		}
		_, _ = io.WriteString(w, "data")
	})}})
	get := func(u, redirectTo string) error {
		hops, redirect = nil, redirectTo
		return c.DownloadFile(context.Background(), u, filepath.Join(t.TempDir(), "f"))
	}

	if err := get("http://files.slack.com/a.png", ""); err == nil || len(hops) != 0 {
		t.Fatalf("plain http: err=%v, %d requests sent", err, len(hops))
	}
	if err := get("https://files.slack.com/a.png", "http://files.slack.com/a.png"); err == nil || len(hops) != 1 {
		t.Fatalf("redirect to http: err=%v, %d requests sent", err, len(hops))
	}
	if err := get("https://files.slack.com/a.png", "https://cdn.example.com/a.png"); err != nil || len(hops) != 2 {
		t.Fatalf("redirect to CDN: err=%v, %d requests sent", err, len(hops))
	}
	if !strings.Contains(hops[0].Header.Get("Authorization"), secret) {
		t.Fatal("Slack should receive the credentials")
	}
	if hops[1].Header.Get("Authorization") != "" || hops[1].Header.Get("Cookie") != "" {
		t.Fatal("credentials were forwarded to another host")
	}
}

func TestDownloadRefusesPrivateNetwork(t *testing.T) {
	reached := false
	srv := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true }))
	defer srv.Close()
	c := NewClient("T1", "xoxc-test", "xoxd-test")
	port := srv.URL[strings.LastIndex(srv.URL, ":"):]
	for _, host := range []string{"127.0.0.1", "localhost"} {
		err := c.DownloadFile(context.Background(), "https://"+host+port+"/", filepath.Join(t.TempDir(), "f"))
		if err == nil || !strings.Contains(err.Error(), "private network") {
			t.Errorf("%s: err = %v", host, err)
		}
	}
	// Behind a proxy the address can't be checked at dial time.
	tr := newPublicTransport(&http.Transport{Proxy: func(*http.Request) (*url.URL, error) { return url.Parse(srv.URL) }})
	req := httptest.NewRequest(http.MethodGet, "https://169.254.169.254/latest", nil)
	if _, err := tr.RoundTrip(req); err == nil || !strings.Contains(err.Error(), "private network") {
		t.Errorf("via proxy: err = %v", err)
	}
	if reached {
		t.Fatal("the local server was contacted")
	}

	for addr, want := range map[string]bool{
		"8.8.8.8": true, "2606:4700::1111": true,
		"10.0.0.1": false, "192.168.1.1": false, "169.254.169.254": false, "100.100.100.100": false,
		"0.0.0.0": false, "::1": false, "::ffff:127.0.0.1": false, "fd00::1": false, "fe80::1": false,
	} {
		if got := isPublicAddr(netip.MustParseAddr(addr)); got != want {
			t.Errorf("isPublicAddr(%s) = %v", addr, got)
		}
	}
}
