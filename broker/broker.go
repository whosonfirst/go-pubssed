// Package broker provides an HTTP handler that relays messages from a PubSub subscriber
// to any number of connected Server-Sent Events (SSE) clients.
package broker

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/sfomuseum/go-pubsub/subscriber"
)

// The number of messages that can be queued for a client before new ones are dropped.
const client_buffer_size = 16

// Broker receives messages from a subscriber and broadcasts them to all connected SSE clients.
type Broker struct {
	clients      map[chan string]bool
	messages     chan string
	new_clients  chan chan string
	bunk_clients chan chan string
	done         chan struct{}
}

// NewBroker returns a new Broker. Call Start to begin relaying messages.
func NewBroker() (*Broker, error) {

	b := Broker{
		clients:      make(map[chan string]bool),
		messages:     make(chan string),
		new_clients:  make(chan (chan string)),
		bunk_clients: make(chan (chan string)),
		done:         make(chan struct{}),
	}

	return &b, nil
}

// Start runs the broker until ctx is cancelled or the subscriber stops listening.
func (b *Broker) Start(ctx context.Context, sub subscriber.Subscriber) error {

	if sub == nil {
		return fmt.Errorf("Missing subscriber")
	}

	ctx, cancel := context.WithCancel(ctx)

	// set up the SSE monitor

	logger := slog.Default()
	logger.Debug("Start broker", "subscriber", fmt.Sprintf("%T", sub))

	go func() {

		defer close(b.done)

		for {

			select {

			case <-ctx.Done():
				logger.Debug("Broker received done signal, exiting")
				return

			case s := <-b.new_clients:

				b.clients[s] = true

			case s := <-b.bunk_clients:

				delete(b.clients, s)
				// We used to explicitly close(s) here. We should
				// really have been closing it below in the req.Context().Done()
				// block. Either way, don't since it is unnecessary and
				// seems to make Go start eating 100% of CPU...
				// log.Println("Removed client")

			case msg := <-b.messages:

				logger.Debug("Broadcast message to clients", "count", len(b.clients))

				// Never block here: a client which has disconnected (or stalled)
				// would otherwise wedge the broker for everyone else
				for s := range b.clients {
					select {
					case s <- msg:
					default:
						logger.Warn("Client is not receiving, message dropped")
					}
				}
			}
		}
	}()

	// set up the PubSub monitor

	go func() {

		// If the subscriber stops, shut the broker down so that clients are
		// not left connected to a stream that will never produce anything.
		defer cancel()

		logger.Debug("Listen for pub sub messages")

		err := sub.Listen(ctx, b.messages)

		if err != nil && ctx.Err() == nil {
			logger.Error("Subscriber stopped listening", "error", err)
		}
	}()

	return nil
}

// HandlerFunc returns an http.HandlerFunc that streams broadcast messages to the client
// until the client disconnects or the Broker stops.
func (b *Broker) HandlerFunc() (http.HandlerFunc, error) {
	return b.HandlerFuncWithTimeout(nil)
}

// HandlerFuncWithTimeout is like HandlerFunc but, if ttl is not nil, closes each client
// stream after that duration has elapsed.
func (b *Broker) HandlerFuncWithTimeout(ttl *time.Duration) (http.HandlerFunc, error) {

	f := func(w http.ResponseWriter, r *http.Request) {

		logger := slog.Default()
		logger = logger.With("remote addr", r.RemoteAddr)

		if ttl != nil {
			logger = logger.With("ttl", ttl.String())
		}

		t1 := time.Now()
		logger.Debug("Start broker HTTP handler", "time", t1)

		defer func() {
			logger.Debug("Finish handler", "time", time.Since(t1))
		}()

		fl, ok := w.(http.Flusher)

		if !ok {
			logger.Error("Writer does not support streaming")
			http.Error(w, "Streaming unsupported!", http.StatusInternalServerError)
			return
		}

		select {
		case <-b.done:
			http.Error(w, "Broker is not running", http.StatusServiceUnavailable)
			return
		default:
		}

		ctx := r.Context()

		if ttl != nil {

			c, cancel := context.WithTimeout(ctx, *ttl)
			defer cancel()

			ctx = c
		}

		notify := ctx.Done()

		messageChan := make(chan string, client_buffer_size)

		select {
		case b.new_clients <- messageChan:
		case <-b.done:
			http.Error(w, "Broker is not running", http.StatusServiceUnavailable)
			return
		case <-notify:
			return
		}

		defer func() {
			select {
			case b.bunk_clients <- messageChan:
			case <-b.done:
			}
		}()

		// Set the headers related to event streaming.

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")

		// https://stackoverflow.com/questions/27898622/server-sent-events-stopped-work-after-enabling-ssl-on-proxy
		// https://www.nginx.com/resources/wiki/start/topics/examples/x-accel/#X-Accel-Buffering

		w.Header().Set("X-Accel-Buffering", "no")

		// For CORS stuff please use https://github.com/rs/cors

		// Send the headers now, rather than with the first message, so that
		// clients (EventSource.onopen) know the connection has been established
		fl.Flush()

		for {

			select {
			case <-notify:
				logger.Debug("Handler received signal, stopping handler")
				return
			case <-b.done:
				logger.Debug("Broker stopped, stopping handler")
				return
			case msg := <-messageChan:
				fmt.Fprint(w, formatEvent(msg))
				fl.Flush()
			}
		}

	}

	return http.HandlerFunc(f), nil
}

// formatEvent encodes msg as a single SSE event. Each line of the message gets
// its own "data:" field so that embedded newlines can't corrupt the stream or
// inject other SSE fields.
func formatEvent(msg string) string {

	msg = strings.ReplaceAll(msg, "\r\n", "\n")
	msg = strings.ReplaceAll(msg, "\r", "\n")

	var sb strings.Builder

	for _, line := range strings.Split(msg, "\n") {
		sb.WriteString("data: ")
		sb.WriteString(line)
		sb.WriteString("\n")
	}

	sb.WriteString("\n")
	return sb.String()
}
