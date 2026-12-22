package subscriber

import (
	"context"
)

// ChannelSubscriber forwards messages from a caller-owned Go channel.
type ChannelSubscriber struct {
	Subscriber
	channel chan string
}

// NewChannelSubscriberWithChannel returns a subscriber that reads from ch.
func NewChannelSubscriberWithChannel(ctx context.Context, ch chan string) (Subscriber, error) {

	sub := &ChannelSubscriber{
		channel: ch,
	}

	return sub, nil
}

// Listen forwards messages in receive order to messages_ch. It returns nil
// when the input channel is drained and closed or ctx is canceled.
func (sub *ChannelSubscriber) Listen(ctx context.Context, messages_ch chan string) error {

	for {
		select {
		case <-ctx.Done():
			return nil
		case msg, ok := <-sub.channel:

			if !ok {
				return nil
			}

			err := sendMessage(ctx, messages_ch, msg)

			if err != nil {
				return nil
			}
		}
	}
}

// Close leaves both channels open and returns nil.
func (sub *ChannelSubscriber) Close() error {
	return nil
}
