package subscriber

import (
	"context"
	"fmt"
	"net/url"

	"github.com/aaronland/go-aws/v3/auth"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"gocloud.dev/pubsub"
	"gocloud.dev/pubsub/awssnssqs"
)

// GoCloudSubscriber receives messages from a Go Cloud Pub/Sub subscription.
type GoCloudSubscriber struct {
	Subscriber
	subscription *pubsub.Subscription
}

func init() {
	RegisterGoCloudSubscribers(context.Background())
}

// RegisterGoCloudSubscribers registers awssqs-creds and the subscription
// schemes known to Go Cloud's default URL mux. Call it again after adding
// subscription drivers.
func RegisterGoCloudSubscribers(ctx context.Context) error {

	to_register := []string{
		"awssqs-creds",
	}

	for _, scheme := range pubsub.DefaultURLMux().SubscriptionSchemes() {
		to_register = append(to_register, scheme)
	}

	for _, scheme := range to_register {
		MustRegisterSubscriber(ctx, scheme, NewGoCloudSubscriber)
	}

	return nil
}

// NewGoCloudSubscriber opens a Go Cloud subscription using uri.
// For awssqs-creds://, specify the AWS region, credentials and queue-url
// as query parameters. Other URIs are passed to [pubsub.OpenSubscription].
func NewGoCloudSubscriber(ctx context.Context, uri string) (Subscriber, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	var subscription *pubsub.Subscription

	switch u.Scheme {
	case "awssqs-creds":

		q := u.Query()

		region := q.Get("region")
		credentials := q.Get("credentials")
		queue_url := q.Get("queue-url")

		cfg_q := url.Values{}
		cfg_q.Set("credentials", credentials)

		cfg_url := url.URL{
			Scheme:   "aws",
			Host:     region,
			RawQuery: cfg_q.Encode(),
		}

		cfg_uri := cfg_url.String()
		cfg, err := auth.NewConfig(ctx, cfg_uri)

		if err != nil {
			return nil, fmt.Errorf("Failed to create new session for credentials '%s', %w", credentials, err)
		}

		cl := sqs.NewFromConfig(cfg)

		// https://gocloud.dev/howto/pubsub/publish/#sqs-ctor

		subscription = awssnssqs.OpenSubscriptionV2(ctx, cl, queue_url, nil)

	default:

		sub, err := pubsub.OpenSubscription(ctx, uri)

		if err != nil {
			return nil, err
		}

		subscription = sub
	}

	sub := &GoCloudSubscriber{
		subscription: subscription,
	}

	return sub, nil
}

// Listen acknowledges each message once its body has been sent to msg_ch,
// without waiting for the receiver to process it. Use [GoCloudSubscriber.ListenFunc]
// to defer acknowledgment until processing succeeds.
func (sub *GoCloudSubscriber) Listen(ctx context.Context, msg_ch chan string) error {

	handle := func(ctx context.Context, msg string) error {
		return sendMessage(ctx, msg_ch, msg)
	}

	return sub.ListenFunc(ctx, handle)
}

// ListenFunc calls handle with each message body in receive order and
// acknowledges the message only after handle returns nil. If handle fails,
// ListenFunc requests redelivery when supported and returns the wrapped error.
// It returns nil when ctx is canceled and returns an error if receiving fails.
func (sub *GoCloudSubscriber) ListenFunc(ctx context.Context, handle func(context.Context, string) error) error {

	for {

		msg, err := sub.subscription.Receive(ctx)

		if err != nil {

			if ctx.Err() != nil {
				return nil
			}

			return err
		}

		body := string(msg.Body)
		err = handle(ctx, body)

		if err != nil {

			if msg.Nackable() {
				msg.Nack()
			}

			return fmt.Errorf("Failed to deliver message, %w", err)
		}

		msg.Ack()
	}
}

// Close shuts down the subscription and waits for pending acknowledgments.
func (sub *GoCloudSubscriber) Close() error {
	ctx := context.Background()
	return sub.subscription.Shutdown(ctx)
}
