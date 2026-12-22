package listener

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func serve(t *testing.T, body string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, body)
	}))
}

func collect(t *testing.T, body string) ([]string, error) {
	t.Helper()
	srv := serve(t, body)
	defer srv.Close()

	var got []string
	l, err := NewListener(srv.URL, func(m string) error {
		got = append(got, m)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return got, l.Start()
}

func TestListenerReceivesDataLinesOnly(t *testing.T) {
	got, err := collect(t, "data: one\n\n: comment\n\nevent: x\n\ndata: two\n\n")

	if !errors.Is(err, io.EOF) {
		t.Fatalf("expected wrapped io.EOF, got %v", err)
	}
	if len(got) != 2 || got[0] != "one" || got[1] != "two" {
		t.Fatalf("unexpected messages: %v", got)
	}
}

func TestListenerCallbackErrorStops(t *testing.T) {
	srv := serve(t, "data: one\n\ndata: two\n\n")
	defer srv.Close()

	boom := errors.New("boom")
	calls := 0
	l, _ := NewListener(srv.URL, func(string) error { calls++; return boom })

	err := l.Start()

	if !errors.Is(err, boom) {
		t.Fatalf("expected callback error, got %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected 1 call, got %d", calls)
	}
}

func TestListenerBadEndpoint(t *testing.T) {
	l, _ := NewListener("http://127.0.0.1:1/", func(string) error { return nil })
	err := l.Start()

	if err == nil {
		t.Fatal("expected error")
	}
}

func TestListenerPayloadContainingDelimiter(t *testing.T) {
	got, _ := collect(t, "data: {\"a\": 1}\n\n")
	if len(got) != 1 || got[0] != `{"a": 1}` {
		t.Fatalf("unexpected messages: %v", got)
	}
}

func TestListenerMultilineAndNoSpace(t *testing.T) {
	got, _ := collect(t, "data:a\ndata: b\n\n")
	if len(got) != 1 || got[0] != "a\nb" {
		t.Fatalf("unexpected messages: %q", got)
	}
}

func TestListenerNon200(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()

	called := false
	l, _ := NewListener(srv.URL, func(string) error { called = true; return nil })
	err := l.Start()

	if err == nil || called {
		t.Fatalf("expected status error, got %v (called=%v)", err, called)
	}
}
