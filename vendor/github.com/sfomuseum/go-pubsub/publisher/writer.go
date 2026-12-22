package publisher

import (
	"context"
	"io"
)

// PublisherWriter adapts a [Publisher] to [io.WriteCloser].
type PublisherWriter struct {
	io.WriteCloser
	publisher Publisher
}

// NewWriter returns a writer that publishes each write as one message to p.
// Closing the writer also closes p.
func NewWriter(p Publisher) io.WriteCloser {

	pwr := &PublisherWriter{
		publisher: p,
	}

	return pwr
}

// Write publishes p as a string using [context.Background]. It returns
// len(p) on success or zero and the publishing error on failure.
func (pwr *PublisherWriter) Write(p []byte) (int, error) {

	ctx := context.Background()
	err := pwr.publisher.Publish(ctx, string(p))

	if err != nil {
		return 0, err
	}

	return len(p), nil
}

// Close closes the underlying publisher and returns its error.
func (pwr *PublisherWriter) Close() error {
	return pwr.publisher.Close()
}
