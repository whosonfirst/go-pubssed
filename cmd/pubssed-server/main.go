// pubssed-server relays messages from a PubSub subscription to connected Server-Sent Events (SSE) clients.
package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sfomuseum/go-pubsub/subscriber"
	"github.com/whosonfirst/go-pubssed/broker"
)

// FS contains the demo web page served when the -enable-demo flag is set.
//
//go:embed index.html index.js
var FS embed.FS

func main() {

	var sse_host = flag.String("sse-host", "localhost", "SSE host")
	var sse_port = flag.Int("sse-port", 8080, "SSE port")
	var sse_endpoint = flag.String("sse-endpoint", "/sse", "SSE endpoint")

	var subscription_uri = flag.String("subscription-uri", "redis://?host=localhost&port=6379&channel=pubssed", "...")

	var verbose = flag.Bool("verbose", false, "Enable verbose (debug) logging")
	enable_demo := flag.Bool("enable-demo", false, "...")

	flag.Parse()

	if *verbose {
		slog.SetLogLoggerLevel(slog.LevelDebug)
		slog.Debug("Verbose logging enabled")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	slog.Debug("SERVER", "sub", *subscription_uri)
	sub, err := subscriber.NewSubscriber(ctx, *subscription_uri)

	if err != nil {
		log.Fatalf("Failed to create subscription for '%s', %v", *subscription_uri, err)
	}

	defer sub.Close()

	br, err := broker.NewBroker()

	if err != nil {
		log.Fatal(err)
	}

	err = br.Start(ctx, sub)

	if err != nil {
		log.Fatalf("Failed to start broker, %v", err)
	}

	mux := http.NewServeMux()

	sse_handler, err := br.HandlerFunc()

	if err != nil {
		log.Fatal(err)
	}

	mux.HandleFunc(*sse_endpoint, sse_handler)

	if *enable_demo {
		http_fs := http.FS(FS)
		fs_handler := http.FileServer(http_fs)
		mux.Handle("/", fs_handler)
	}

	sse_addr := fmt.Sprintf("%s:%d", *sse_host, *sse_port)
	log.Printf("Listening on %s\n", sse_addr)

	// No WriteTimeout: SSE responses are long-lived.
	server := &http.Server{
		Addr:              sse_addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		<-ctx.Done()

		// Open SSE streams never finish on their own so don't wait for them forever.
		shutdown_ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		err := server.Shutdown(shutdown_ctx)

		if err != nil {
			server.Close()
		}
	}()

	err = server.ListenAndServe()

	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
