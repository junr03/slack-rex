package slack

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"testing/iotest"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Slack may have processed a request whose response was lost, so sends must not be repeated.
func TestLostResponseNeverRepeatsASend(t *testing.T) {
	calls := 0
	c := NewClient("T1", "xoxc-test", "xoxd-test")
	c.SetHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			return nil, io.EOF
		}
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"ok":true}`))}, nil
	})})

	_, err := c.PostMessage(context.Background(), "C1", "hi", "", false)
	if calls != 1 {
		t.Fatalf("chat.postMessage was sent %d times", calls)
	}
	if err == nil || !strings.Contains(err.Error(), "may already have been delivered") {
		t.Fatalf("err = %v", err)
	}

	// Failures after Slack has the request are just as ambiguous; a failed dial is not.
	for name, tt := range map[string]struct {
		rt   roundTripFunc
		warn bool
	}{
		"response cut off": {func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(iotest.ErrReader(io.ErrUnexpectedEOF))}, nil
		}, true},
		"server error": {func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 502, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("bad gateway"))}, nil
		}, true},
		"timeout": {func(*http.Request) (*http.Response, error) { return nil, os.ErrDeadlineExceeded }, true},
		"never connected": {func(*http.Request) (*http.Response, error) {
			return nil, &net.OpError{Op: "dial", Err: errors.New("connection refused")}
		}, false},
	} {
		c.SetHTTPClient(&http.Client{Transport: tt.rt})
		_, err := c.PostMessage(context.Background(), "C1", "hi", "", false)
		if err == nil || strings.Contains(err.Error(), "may already have been delivered") != tt.warn {
			t.Errorf("%s: err = %v, want warning=%v", name, err, tt.warn)
		}
	}

	c.SetHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			return nil, io.EOF
		}
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"ok":true}`))}, nil
	})})
	calls = 0
	if err := c.postForm(context.Background(), "conversations.mark", nil, nil); err != nil || calls != 2 {
		t.Fatalf("repeatable methods should still retry: calls=%d err=%v", calls, err)
	}
}
