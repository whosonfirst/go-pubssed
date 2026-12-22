// pubssed-broadcast publishes timestamps to a PubSub channel for testing pubssed servers.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sfomuseum/go-pubsub/publisher"
)

func main() {

	var interval = flag.Duration("interval", 0, "Time to wait between messages. Default is to publish as fast as possible.")

	var publisher_uri = flag.String("publisher-uri", "redis://?host=localhost&port=6379&channel=pubssed", "...")

	var verbose = flag.Bool("verbose", false, "Enable verbose (debug) logging")

	flag.Parse()

	if *verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose logging enabled")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pub, err := publisher.NewPublisher(ctx, *publisher_uri)

	if err != nil {
		log.Fatalf("Failed to create publisher, %v", err)
	}

	defer pub.Close()

	logger := slog.Default()
	logger = logger.With("publisher", *publisher_uri)

	for ctx.Err() == nil {

		now := fmt.Sprintf("%v", time.Now())
		logger.Info("Publish", "message", now)

		err := pub.Publish(ctx, now)

		if err != nil && ctx.Err() == nil {
			logger.Error("Failed to publish message", "error", err)
			time.Sleep(time.Second)
			continue
		}

		if *interval > 0 {
			select {
			case <-time.After(*interval):
			case <-ctx.Done():
			}
		}
	}
}
