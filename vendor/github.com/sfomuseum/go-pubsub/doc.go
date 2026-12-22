// Package pubsub provides Redis configuration shared by the publisher and
// subscriber packages.
//
// Use [github.com/sfomuseum/go-pubsub/publisher.NewPublisher] to send messages
// and [github.com/sfomuseum/go-pubsub/subscriber.NewSubscriber] to receive them.
// Each URI scheme selects a registered implementation.
package pubsub
