// Package listener provides a client for consuming events from a pubssed (Server-Sent Events) endpoint.
package listener

import (
	"bufio"
	"fmt"
	"net/http"
	"strings"
)

// Listener connects to a pubssed (Server-Sent Events) endpoint and invokes a callback
// for every event it receives.
type Listener struct {
	client   *http.Client
	endpoint string
	callback ListenerFunc
}

// ListenerFunc is the callback invoked with the data of each event received by a Listener.
// Returning an error stops the Listener.
type ListenerFunc func(string) error

// NewListener returns a new Listener that will connect to endpoint and invoke callback
// for each event received.
func NewListener(endpoint string, callback ListenerFunc) (*Listener, error) {

	client := &http.Client{}

	l := Listener{
		client:   client,
		endpoint: endpoint,
		callback: callback,
	}

	return &l, nil
}

// Start connects to the Listener's endpoint and blocks, invoking the callback for each
// event, until the connection fails or ends (in which case the returned error wraps io.EOF)
// or the callback returns an error.
func (l *Listener) Start() error {

	req, err := http.NewRequest("GET", l.endpoint, nil)

	if err != nil {
		return fmt.Errorf("Failed to create new request, %w", err)
	}

	req.Header.Set("Cache-Control", "no-cache")
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Connection", "keep-alive")
	//req.Header.Set("Accept", "text/event-stream")

	res, err := l.client.Do(req)

	if err != nil {
		return fmt.Errorf("Failed to request %s, %w", l.endpoint, err)
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("Unexpected status from %s: %s", l.endpoint, res.Status)
	}

	br := bufio.NewReader(res.Body)

	var data []string

	for {
		line, err := br.ReadString('\n')

		if err != nil {
			return fmt.Errorf("Failed to read bytes, %w", err)
		}

		line = strings.TrimRight(line, "\r\n")

		// A blank line terminates an event; multiple data fields are joined by newlines.
		if line == "" {

			if len(data) == 0 {
				continue
			}

			msg := strings.Join(data, "\n")
			data = nil

			err = l.callback(msg)

			if err != nil {
				return fmt.Errorf("Listener callback failed, %w", err)
			}

			continue
		}

		if !strings.HasPrefix(line, "data:") {
			continue
		}

		value := strings.TrimPrefix(line, "data:")
		value = strings.TrimPrefix(value, " ")

		data = append(data, value)
	}
}
