# wahago

`wahago` is a typed Go client for the [WAHA HTTP API](https://waha.devlike.pro/), generated from the bundled OpenAPI 3.1 contract.

The [complete API reference](docs/API.md) covers every operation, request field, response variant, generated model, and error behavior.

## Installation

```sh
go get github.com/vsatec/wahago
```

## Quick start

```go
package main

import (
    "context"
    "log"

    "github.com/vsatec/wahago"
)

func main() {
    ctx := context.Background()

    client, err := wahago.NewClient(
        wahago.WithBaseURL("http://localhost:3000"),
        wahago.WithAPIKey("your-api-key"),
    )
    if err != nil {
        log.Fatal(err)
    }

    response, err := client.ChattingControllerSendText(ctx, wahago.ChattingControllerSendTextRequest{
        Body: wahago.MessageTextRequest{
            Session: "default",
            ChatID:  "5511999999999@c.us",
            Text:    "Hello!",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    log.Printf("sent with status %d and id %s", response.StatusCode, response.JSON201.ID)
}
```

Every OpenAPI operation has its own method, request type when needed, typed response envelope, route constant, and unit test. Optional request fields use pointers so an omitted value remains distinguishable from its zero value.

## Client configuration

- `WithBaseURL` selects an absolute WAHA server URL.
- `WithHTTPClient` supplies a custom transport for timeouts, tracing, or retries.
- `WithAPIKey` configures the `X-Api-Key` header on secured operations.
- `WithRequestEditor` appends a hook for request-level headers, tracing, or signatures.

`NewClient` defaults to `http://localhost:3000` and `http.DefaultClient`. A configured client is safe for concurrent use.

## Responses and errors

Each response contains `StatusCode`, `ContentType`, `Header`, the raw `Body`, the original `HTTPResponse`, and status-specific decoded fields such as `JSON200`, `JSON201`, or `Binary200`.

Statuses declared by the OpenAPI contract return a typed response with a nil error, even when the status represents a service error. An undeclared status returns `*wahago.APIError`, retaining the status, method, route, headers, and raw body:

```go
var apiErr *wahago.APIError
if errors.As(err, &apiErr) {
    log.Printf("WAHA returned %d: %s", apiErr.StatusCode, apiErr.Body)
}
```

Local failures—context, encoding, request editing, transport, body reading, and response decoding—are returned as wrapped errors. The client does not validate required fields before sending; consult the [method inputs and model catalog](docs/API.md#operations).

## Regeneration

Regenerate the client after replacing `internal/spec/openapi.json`:

```sh
go generate ./...
go test ./...
```
