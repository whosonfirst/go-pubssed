package publisher

import (
	"context"
	"fmt"
	"net/url"

	"github.com/redis/go-redis/v9"
	"github.com/sfomuseum/go-pubsub"
)

// RedisPublisher publishes messages to a single Redis channel.
type RedisPublisher struct {
	Publisher
	redis_client  *redis.Client
	redis_channel string
}

func init() {
	MustRegisterPublisher(context.Background(), "redis", NewRedisPublisher)
}

// NewRedisPublisher creates a publisher for a URI such as redis://events.
// See [pubsub.RedisConfigFromURL] for channel and server options.
func NewRedisPublisher(ctx context.Context, uri string) (Publisher, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, err
	}

	endpoint, channel, err := pubsub.RedisConfigFromURL(u)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive Redis config from URI, %w", err)
	}

	client := redis.NewClient(&redis.Options{
		Addr: endpoint,
	})

	p := &RedisPublisher{
		redis_client:  client,
		redis_channel: channel,
	}

	return p, nil
}

// Publish sends msg using Redis PUBLISH. Success does not imply that any
// subscribers were listening.
func (p *RedisPublisher) Publish(ctx context.Context, msg string) error {

	err := ctx.Err()

	if err != nil {
		return err
	}

	cmd := p.redis_client.Publish(ctx, p.redis_channel, msg)
	err = cmd.Err()

	if err != nil {
		return fmt.Errorf("Failed to publish message, %w", err)
	}

	return nil
}

// Close closes the publisher's Redis client.
func (p *RedisPublisher) Close() error {
	return p.redis_client.Close()
}
