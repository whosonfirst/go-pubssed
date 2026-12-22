// Package publisher sends string messages to destinations selected by URI.
// Use [NewPublisher] for registered schemes or [NewChannelPublisherWithChannel]
// for an existing Go channel. Close the publisher after the last message.
package publisher

import (
	"context"
	"sync"

	"github.com/aaronland/go-roster/v2"
)

// Keep repeated registrations of the same scheme idempotent.
var register_mu sync.Mutex
var register_map = map[string]bool{}

// Publisher sends messages to a destination.
type Publisher interface {
	// Publish sends one message and returns any delivery error.
	Publish(context.Context, string) error
	// Close releases the publisher's resources.
	Close() error
}

// PublisherInitializeFunc creates a publisher from its full URI.
type PublisherInitializeFunc func(ctx context.Context, uri string) (Publisher, error)

var publishers = roster.NewRegistry[Publisher]()

// MustRegisterPublisher is like [RegisterPublisher] but panics if registration fails.
func MustRegisterPublisher(ctx context.Context, scheme string, f PublisherInitializeFunc) {

	err := RegisterPublisher(ctx, scheme, f)

	if err != nil {
		panic(err)
	}
}

// RegisterPublisher associates f with a URI scheme such as "redis", without
// the "://" suffix. Registering the same spelling again leaves the first
// factory in place. A scheme differing only in case returns a duplicate error.
func RegisterPublisher(ctx context.Context, scheme string, f PublisherInitializeFunc) error {

	register_mu.Lock()
	defer register_mu.Unlock()

	_, exists := register_map[scheme]

	if exists {
		return nil
	}

	factory := roster.Factory[Publisher](f)
	err := publishers.Register(ctx, scheme, factory)

	if err != nil {
		return err
	}

	register_map[scheme] = true
	return nil
}

// PublisherSchemes returns the registered schemes in sorted order, each
// formatted as a lowercase string ending in "://".
func PublisherSchemes() []string {

	ctx := context.Background()
	return publishers.Schemes(ctx)
}

// NewPublisher calls the factory registered for the scheme in uri.
// It returns an error if the URI cannot be parsed, the scheme is unknown,
// or the factory fails. The caller is responsible for closing the publisher.
func NewPublisher(ctx context.Context, uri string) (Publisher, error) {

	return publishers.New(ctx, uri)
}
