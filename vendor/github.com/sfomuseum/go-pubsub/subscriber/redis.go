package subscriber

import (
	"context"
	"fmt"
	"net/url"

	"github.com/redis/go-redis/v9"
	"github.com/sfomuseum/go-pubsub"
)

// RedisSubscriber receives messages from Redis channels matching a pattern.
type RedisSubscriber struct {
	Subscriber
	redis_client  *redis.Client
	redis_channel string
}

func init() {
	MustRegisterSubscriber(context.Background(), "redis", NewRedisSubscriber)
}

// NewRedisSubscriber creates a subscriber for a URI such as redis://events.
// The channel returned by [pubsub.RedisConfigFromURL] is a Redis PSUBSCRIBE
// pattern, so redis://events.* matches multiple channels.
func NewRedisSubscriber(ctx context.Context, uri string) (Subscriber, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	endpoint, channel, err := pubsub.RedisConfigFromURL(u)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive Redis config from URI, %w", err)
	}

	redis_client := redis.NewClient(&redis.Options{
		Addr: endpoint,
	})

	s := &RedisSubscriber{
		redis_client:  redis_client,
		redis_channel: channel,
	}

	return s, nil
}

// Listen forwards matching message payloads to messages_ch until ctx is
// canceled or Redis returns a receive error. Cancellation returns nil.
func (s *RedisSubscriber) Listen(ctx context.Context, messages_ch chan string) error {

	pubsub_client := s.redis_client.PSubscribe(ctx, s.redis_channel)
	defer pubsub_client.Close()

	// Interrupt a pending network read even when the context has no deadline.
	stop := context.AfterFunc(ctx, func() {
		pubsub_client.Close()
	})

	defer stop()

	for {

		msg, err := pubsub_client.ReceiveMessage(ctx)

		if err != nil {

			if ctx.Err() != nil {
				return nil
			}

			return fmt.Errorf("Failed to receive message, %w", err)
		}

		err = sendMessage(ctx, messages_ch, msg.Payload)

		if err != nil {
			return nil
		}
	}
}

// Close closes the subscriber's Redis client.
func (s *RedisSubscriber) Close() error {
	return s.redis_client.Close()
}
