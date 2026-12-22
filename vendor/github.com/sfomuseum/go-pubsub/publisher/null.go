package publisher

import (
	"context"
)

// NullPublisher discards every message.
type NullPublisher struct {
	Publisher
}

func init() {
	MustRegisterPublisher(context.Background(), "null", NewNullPublisher)
}

// NewNullPublisher returns a publisher that discards messages. It ignores uri.
func NewNullPublisher(ctx context.Context, uri string) (Publisher, error) {

	pub := &NullPublisher{}
	return pub, nil
}

// Publish discards msg and returns nil.
func (pub *NullPublisher) Publish(ctx context.Context, msg string) error {

	return nil
}

// Close returns nil because the publisher holds no resources.
func (pub *NullPublisher) Close() error {
	return nil
}
