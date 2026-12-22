package publisher

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strconv"
)

// StdoutPublisher writes messages to standard output.
type StdoutPublisher struct {
	Publisher
	apply_newline bool
}

func init() {
	MustRegisterPublisher(context.Background(), "stdout", NewStdoutPublisher)
}

// NewStdoutPublisher creates a publisher that writes messages unchanged by
// default. Use stdout://?newline=true to append a newline to each message.
// A nonempty newline value must be accepted by [strconv.ParseBool].
func NewStdoutPublisher(ctx context.Context, uri string) (Publisher, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	q := u.Query()

	pub := &StdoutPublisher{}

	if q.Get("newline") != "" {

		v, err := strconv.ParseBool(q.Get("newline"))

		if err != nil {
			return nil, fmt.Errorf("Failed to parse ?newline= parameter, %w", err)
		}

		pub.apply_newline = v
	}

	return pub, nil
}

// Publish writes msg and any configured newline to [os.Stdout].
// It returns any write error.
func (pub *StdoutPublisher) Publish(ctx context.Context, msg string) error {

	if pub.apply_newline {
		msg = fmt.Sprintf("%s\n", msg)
	}

	_, err := os.Stdout.WriteString(msg)
	return err
}

// Close leaves standard output open and returns nil.
func (pub *StdoutPublisher) Close() error {
	return nil
}
