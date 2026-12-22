package publisher

import (
	"context"
	"fmt"
	"net/url"

	"github.com/aaronland/go-aws/v3/auth"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"gocloud.dev/pubsub"
	"gocloud.dev/pubsub/awssnssqs"
)

// GoCloudPublisher sends messages through a Go Cloud Pub/Sub topic.
type GoCloudPublisher struct {
	Publisher
	topic *pubsub.Topic
}

func init() {
	RegisterGoCloudPublishers(context.Background())
}

// RegisterGoCloudPublishers registers awssqs-creds and the topic schemes
// known to Go Cloud's default URL mux. Call it again after adding topic drivers.
func RegisterGoCloudPublishers(ctx context.Context) error {

	to_register := []string{
		"awssqs-creds",
	}

	for _, scheme := range pubsub.DefaultURLMux().TopicSchemes() {
		to_register = append(to_register, scheme)
	}

	for _, scheme := range to_register {
		MustRegisterPublisher(ctx, scheme, NewGoCloudPublisher)
	}

	return nil
}

// NewGoCloudPublisher opens a Go Cloud topic using uri.
// For awssqs-creds://, specify the AWS region, credentials and queue-url
// as query parameters. Other URIs are passed to [pubsub.OpenTopic].
func NewGoCloudPublisher(ctx context.Context, uri string) (Publisher, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	var topic *pubsub.Topic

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

		topic = awssnssqs.OpenSQSTopicV2(ctx, cl, queue_url, nil)

	default:

		topic, err = pubsub.OpenTopic(ctx, uri)

		if err != nil {
			return nil, err
		}
	}

	pub := &GoCloudPublisher{
		topic: topic,
	}

	return pub, nil
}

// Publish sends str_msg as the message body and returns the topic's send error.
func (pub *GoCloudPublisher) Publish(ctx context.Context, str_msg string) error {

	msg := &pubsub.Message{
		Body: []byte(str_msg),
	}

	return pub.topic.Send(ctx, msg)
}

// Close shuts down the topic and waits for pending sends to finish.
func (pub *GoCloudPublisher) Close() error {
	ctx := context.Background()
	return pub.topic.Shutdown(ctx)
}
