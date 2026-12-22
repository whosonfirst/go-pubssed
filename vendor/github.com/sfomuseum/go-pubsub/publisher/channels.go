package publisher

import "context"

// ChannelPublisher sends messages to a caller-owned Go channel.
type ChannelPublisher struct {
	Publisher
	channel chan string
}

// NewChannelPublisherWithChannel returns a publisher that sends to ch.
// The caller must keep ch open until all sends have finished.
func NewChannelPublisherWithChannel(ctx context.Context, ch chan string) (Publisher, error) {

	pub := &ChannelPublisher{
		channel: ch,
	}

	return pub, nil
}

// Publish waits until the channel accepts msg or ctx is canceled.
// If cancellation interrupts the send, Publish returns ctx.Err().
func (pub *ChannelPublisher) Publish(ctx context.Context, msg string) error {

	select {
	case <-ctx.Done():
		return ctx.Err()
	case pub.channel <- msg:
		return nil
	}
}

// Close leaves the caller's channel open and returns nil.
func (pub *ChannelPublisher) Close() error {
	return nil
}
