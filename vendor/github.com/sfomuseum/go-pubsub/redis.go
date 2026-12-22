package pubsub

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
)

// REDIS_DEFAULT_HOST is the Redis host used when the host parameter is absent.
const REDIS_DEFAULT_HOST string = "localhost"

// REDIS_DEFAULT_PORT is the Redis port used when the port parameter is absent.
const REDIS_DEFAULT_PORT int = 6379

// RedisConfigFromURL returns the Redis server address and channel name from u.
// The URI authority names the channel, not the server. For example,
// redis://events?host=cache&port=6380 selects channel "events" on cache:6380.
// The channel query parameter overrides the authority. The server defaults to
// localhost:6379. An empty channel or a non-integer port returns an error.
func RedisConfigFromURL(u *url.URL) (string, string, error) {

	channel := u.Host

	q := u.Query()

	host := REDIS_DEFAULT_HOST
	port := REDIS_DEFAULT_PORT

	if q.Has("host") {
		host = q.Get("host")
	}

	if q.Has("port") {
		str_port := q.Get("port")

		v, err := strconv.Atoi(str_port)

		if err != nil {
			return "", "", fmt.Errorf("Failed to parse ?port= parameter, %w", err)
		}

		port = v
	}

	if q.Has("channel") {
		channel = q.Get("channel")
	}

	if channel == "" {
		return "", "", fmt.Errorf("Empty or missing ?channel= parameter")
	}

	str_port := strconv.Itoa(port)
	endpoint := net.JoinHostPort(host, str_port)
	return endpoint, channel, nil
}
