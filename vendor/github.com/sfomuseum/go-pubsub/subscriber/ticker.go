package subscriber

import (
	"context"
	"net/url"
	"time"
)

// TickerSubscriber generates timestamps at one-second intervals.
type TickerSubscriber struct {
	Subscriber
	ticker *time.Ticker
}

func init() {
	MustRegisterSubscriber(context.Background(), "ticker", NewTickerSubscriber)
}

// NewTickerSubscriber starts a one-second ticker for a ticker:// URI.
// The interval is fixed and does not depend on the URI parameters.
func NewTickerSubscriber(ctx context.Context, uri string) (Subscriber, error) {

	_, err := url.Parse(uri)

	if err != nil {
		return nil, err
	}

	t := time.NewTicker(1 * time.Second)

	sub := &TickerSubscriber{
		ticker: t,
	}

	return sub, nil
}

// Listen sends each tick to messages_ch as a timestamp formatted with
// [time.RFC3339]. It returns nil when ctx is canceled.
func (sub *TickerSubscriber) Listen(ctx context.Context, messages_ch chan string) error {

	for {
		select {
		case <-ctx.Done():
			return nil
		case t := <-sub.ticker.C:

			msg := t.Format(time.RFC3339)
			err := sendMessage(ctx, messages_ch, msg)

			if err != nil {
				return nil
			}
		}
	}
}

// Close stops the ticker. It does not unblock Listen; cancel its context first.
func (sub *TickerSubscriber) Close() error {
	sub.ticker.Stop()
	return nil
}
