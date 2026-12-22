// Package subscriber receives string messages from sources selected by URI.
// Use [NewSubscriber] for registered schemes or [NewChannelSubscriberWithChannel]
// for an existing Go channel. Cancel the listening context to stop receiving
// messages, then close the subscriber after Listen returns.
package subscriber

import (
	"context"
	"sync"

	"github.com/aaronland/go-roster/v2"
)

// Keep repeated registrations of the same scheme idempotent.
var register_mu sync.Mutex
var register_map = map[string]bool{}

// Subscriber reads messages from a source and forwards them to a Go channel.
type Subscriber interface {
	// Listen blocks until the source ends, the context is canceled, or an
	// error occurs. The caller owns the output channel and must keep it
	// open while Listen is running.
	Listen(context.Context, chan string) error
	// Close releases the subscriber's resources.
	Close() error
}

// SubscriberInitializeFunc creates a subscriber from its full URI.
type SubscriberInitializeFunc func(ctx context.Context, uri string) (Subscriber, error)

func sendMessage(ctx context.Context, messages_ch chan<- string, msg string) error {

	select {
	case <-ctx.Done():
		return ctx.Err()
	case messages_ch <- msg:
		return nil
	}
}

var subscribers = roster.NewRegistry[Subscriber]()

// MustRegisterSubscriber is like [RegisterSubscriber] but panics if registration fails.
func MustRegisterSubscriber(ctx context.Context, scheme string, f SubscriberInitializeFunc) {

	err := RegisterSubscriber(ctx, scheme, f)

	if err != nil {
		panic(err)
	}
}

// RegisterSubscriber associates f with a URI scheme such as "redis", without
// the "://" suffix. Registering the same spelling again leaves the first
// factory in place. A scheme differing only in case returns a duplicate error.
func RegisterSubscriber(ctx context.Context, scheme string, f SubscriberInitializeFunc) error {

	register_mu.Lock()
	defer register_mu.Unlock()

	_, exists := register_map[scheme]

	if exists {
		return nil
	}

	factory := roster.Factory[Subscriber](f)
	err := subscribers.Register(ctx, scheme, factory)

	if err != nil {
		return err
	}

	register_map[scheme] = true
	return nil
}

// SubscriberSchemes returns the registered schemes in sorted order, each
// formatted as a lowercase string ending in "://".
func SubscriberSchemes() []string {

	ctx := context.Background()
	return subscribers.Schemes(ctx)
}

// NewSubscriber calls the factory registered for the scheme in uri.
// It returns an error if the URI cannot be parsed, the scheme is unknown,
// or the factory fails. The caller is responsible for closing the subscriber.
func NewSubscriber(ctx context.Context, uri string) (Subscriber, error) {

	return subscribers.New(ctx, uri)
}
