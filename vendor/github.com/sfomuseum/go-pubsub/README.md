# go-pubsub

Go package to provide a common interface for abstract publish and subscribe operations.

## Documentation

See the [publisher](https://pkg.go.dev/github.com/sfomuseum/go-pubsub/publisher)
and [subscriber](https://pkg.go.dev/github.com/sfomuseum/go-pubsub/subscriber)
package documentation for supported URIs and message delivery behavior.
The [pubsub](https://pkg.go.dev/github.com/sfomuseum/go-pubsub) package
documents the shared Redis configuration.

To read the documentation for the local checkout, run `go doc -all ./publisher`
or `go doc -all ./subscriber`.

## Tools

`publish -mode stdin` publishes one message per line. `-mode readline` also
stops at a line containing only `.`. Both stop at EOF or on a publishing error.

`subscribe` forwards messages in receive order. For Go Cloud subscriptions it
acknowledges each message only after publishing succeeds. On failure it requests
redelivery when supported and exits with an error. Other subscribers log
publishing failures and continue.

```
$> make cli
go build -mod vendor -ldflags="-s -w" -o bin/publish cmd/publish/main.go
go build -mod vendor -ldflags="-s -w" -o bin/subscribe cmd/subscribe/main.go
```

## Examples

```
$> ./bin/publish \
	-publisher-uri 'awssqs-creds://?region={REGION}&credentials={CREDENTIALS}&queue-url=https://sqs.{REGION}.amazonaws.com/{ACCOUNT}/{QUEUE}' \
	'hello world'
```

```
$> ./bin/subscribe \
	-subscriber-uri 'awssqs-creds://?region={REGION}&credentials={CREDENTIALS}&queue-url=https://sqs.{REGION}.amazonaws.com/{ACCOUNT}/{QUEUE}'
2024/09/04 10:59:57 INFO Listening for messages
hello world
```

## See also

* https://gocloud.dev/howto/pubsub/
* https://github.com/google/go-cloud/issues/1368
* https://github.com/go-redis/redis/v8