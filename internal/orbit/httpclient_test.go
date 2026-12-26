package orbit

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHTTPSendGETAndJSONPretty(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("X-Test") != "42" {
			t.Errorf("unexpected request: %s header=%q", r.Method, r.Header.Get("X-Test"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"hello":"world","n":3}`))
	}))
	defer srv.Close()

	res := HTTPSend(HTTPRequest{URL: srv.URL, Headers: map[string]string{"X-Test": "42"}})
	if res.Err != "" || res.Status != 200 {
		t.Fatalf("unexpected response: %+v", res)
	}
	if !strings.Contains(res.Body, "\n") || !strings.Contains(res.Body, `"hello": "world"`) {
		t.Fatalf("JSON not pretty printed: %q", res.Body)
	}
	if res.Size != len(`{"hello":"world","n":3}`) || res.DurationMs < 0 {
		t.Fatalf("bad metadata: %+v", res)
	}
}

func TestHTTPSendPOSTAndStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "text/plain" {
			t.Errorf("unexpected request %s %q", r.Method, r.Header.Get("Content-Type"))
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("missing"))
	}))
	defer srv.Close()
	res := HTTPSend(HTTPRequest{
		Method: "post", URL: srv.URL, Body: "payload",
		Headers: map[string]string{"Content-Type": "text/plain"},
	})
	if res.Err != "" || res.Status != 404 || res.Body != "missing" {
		t.Fatalf("unexpected: %+v", res)
	}
}

func TestHTTPSendErrors(t *testing.T) {
	if r := HTTPSend(HTTPRequest{URL: ""}); r.Err == "" {
		t.Fatal("empty URL should error")
	}
	if r := HTTPSend(HTTPRequest{URL: "mailto:a@b"}); r.Err == "" {
		t.Fatal("non-http scheme should error")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
	}))
	defer srv.Close()
	r := HTTPSend(HTTPRequest{URL: srv.URL, TimeoutMs: 20})
	if r.Err == "" {
		t.Fatal("timeout should set Err")
	}
}

func TestHeadersHelpers(t *testing.T) {
	h := ParseHeaders("# comment\nContent-Type: application/json\nX-A:  b=c \nbadline\n")
	if h["Content-Type"] != "application/json" || h["X-A"] != "b=c" || len(h) != 2 {
		t.Fatalf("ParseHeaders = %#v", h)
	}
	out := FormatHeaders(map[string]string{"B": "2", "A": "1"})
	if out != "A: 1\nB: 2\n" {
		t.Fatalf("FormatHeaders = %q", out)
	}
	if PrettyJSON("not json") != "" {
		t.Fatal("expected empty for non-json")
	}
}

// Ensure context import used (timeouts are exercised through HTTPRequest).
var _ = context.Background
