package subscriber

import (
	"context"
	"fmt"
	"net/url"
	"os"

	"github.com/hpcloud/tail" // Note: We are using a sfomuseum-specific fork by way of a replace directive in go.mod
)

// TailFileSubscriber follows lines appended to a file.
type TailFileSubscriber struct {
	Subscriber
	path string
}

func init() {
	MustRegisterSubscriber(context.Background(), "tail", NewTailFileSubscriber)
}

// NewTailFileSubscriber uses the path in uri, for example tail:///var/log/app.log.
// The file must exist when Listen starts.
func NewTailFileSubscriber(ctx context.Context, uri string) (Subscriber, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	sub := &TailFileSubscriber{
		path: u.Path,
	}

	return sub, nil
}

// Listen starts at the current end of the file and sends each new line to
// messages_ch until ctx is canceled, the tail ends, or an error occurs.
func (sub *TailFileSubscriber) Listen(ctx context.Context, messages_ch chan string) error {

	info, err := os.Stat(sub.path)

	if err != nil {
		return fmt.Errorf("Failed to stat %s, %w", sub.path, err)
	}

	seek_info := &tail.SeekInfo{
		Offset: info.Size(),
	}

	cfg := tail.Config{
		Location: seek_info,
		Follow:   true,
	}

	t, err := tail.TailFile(sub.path, cfg)

	if err != nil {
		return fmt.Errorf("Failed to tail %s, %w", sub.path, err)
	}

	defer t.Cleanup()

	stop := context.AfterFunc(ctx, func() {
		t.Kill(nil)
	})

	defer stop()

	// Drain pending lines on cancellation: tail may be blocked sending one.
	for line := range t.Lines {

		if line.Err != nil {

			if ctx.Err() != nil {
				continue
			}

			t.Kill(line.Err)
			continue
		}

		select {
		case messages_ch <- line.Text:
		case <-ctx.Done():
		}
	}

	err = t.Wait()

	if err != nil {
		return fmt.Errorf("Failed to wait tailing file, %w", err)
	}

	return nil
}

// Close returns nil. Cancel the context passed to Listen to stop following the file.
func (pub *TailFileSubscriber) Close() error {
	return nil
}
