package slack

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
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

	calls = 0
	if err := c.postForm(context.Background(), "conversations.mark", nil, nil); err != nil || calls != 2 {
		t.Fatalf("repeatable methods should still retry: calls=%d err=%v", calls, err)
	}
}
