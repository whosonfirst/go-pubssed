package broker

import (
	"bufio"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakeSub struct{ ch chan string }

func (f *fakeSub) Listen(ctx context.Context, out chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case m := <-f.ch:
			out <- m
		}
	}
}

func (f *fakeSub) Close() error { return nil }

func setup(t *testing.T, ttl *time.Duration) (*httptest.Server, *fakeSub) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	sub := &fakeSub{ch: make(chan string)}
	b, _ := NewBroker()
	err := b.Start(ctx, sub)

	if err != nil {
		t.Fatal(err)
	}
	h, _ := b.HandlerFuncWithTimeout(ttl)
	srv := httptest.NewServer(h)
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close(); cancel() })
	return srv, sub
}

func readData(t *testing.T, r *bufio.Reader) string {
	t.Helper()
	line, err := r.ReadString('\n')
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return strings.TrimSpace(line)
}

func TestBrokerFansOutToAllClients(t *testing.T) {
	srv, sub := setup(t, nil)

	var readers []*bufio.Reader
	for i := 0; i < 3; i++ {
		res, err := http.Get(srv.URL)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		if ct := res.Header.Get("Content-Type"); ct != "text/event-stream" {
			t.Fatalf("content type %q", ct)
		}
		readers = append(readers, bufio.NewReader(res.Body))
	}

	sub.ch <- "hello"

	for _, r := range readers {
		if got := readData(t, r); got != "data: hello" {
			t.Fatalf("got %q", got)
		}
	}
}

func TestBrokerTTLClosesStream(t *testing.T) {
	ttl := 100 * time.Millisecond
	srv, _ := setup(t, &ttl)

	res, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()

	done := make(chan struct{})
	go func() {
		_, _ = bufio.NewReader(res.Body).ReadString('\n')
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("stream not closed after ttl")
	}
}

func TestBrokerDisconnectedClientDoesNotBlockOthers(t *testing.T) {
	srv, sub := setup(t, nil)

	gone, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	gone.Body.Close()

	res, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	r := bufio.NewReader(res.Body)

	for i := 0; i < 50; i++ { // more than client_buffer_size
		select {
		case sub.ch <- "m":
		case <-time.After(2 * time.Second):
			t.Fatal("broker wedged")
		}
	}
	if got := readData(t, r); got != "data: m" {
		t.Fatalf("got %q", got)
	}
}

func TestBrokerMultilineMessage(t *testing.T) {
	srv, sub := setup(t, nil)
	res, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	r := bufio.NewReader(res.Body)

	sub.ch <- "a\nb"
	if readData(t, r) != "data: a" || readData(t, r) != "data: b" {
		t.Fatal("multi-line message not split into data lines")
	}
}

type failingSub struct{ fakeSub }

func (f *failingSub) Listen(ctx context.Context, out chan string) error {
	return errors.New("boom")
}

func TestBrokerStopsWhenSubscriberFails(t *testing.T) {
	b, _ := NewBroker()
	err := b.Start(context.Background(), &failingSub{})

	if err != nil {
		t.Fatal(err)
	}
	h, _ := b.HandlerFunc()
	srv := httptest.NewServer(h)
	defer srv.Close()

	select {
	case <-b.done:
	case <-time.After(2 * time.Second):
		t.Fatal("broker did not stop")
	}

	res, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status %d", res.StatusCode)
	}
}
