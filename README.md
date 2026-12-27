# Go Correlation ID Tracer: HTTP Middleware for Request Tracing

A small Go HTTP middleware that extracts an incoming `X-Correlation-ID` header or generates a secure random ID, stores it in the request context, and echoes it in the response header, built with only the standard library.

Full write-up: https://muhammadrauf.com/go-correlation-id-middleware/

## Features

- Extract or generate: propagates a caller supplied ID, otherwise creates 16 random bytes from `crypto/rand`, hex encoded as 32 characters
- Context injection under a private unexported key type, so other packages cannot collide with or overwrite the value
- Response header set before the next handler runs, so clients always receive the ID
- Standard `net/http` middleware shape, no framework and no external dependencies
- `GetCorrelationID` helper reads the ID from any `context.Context`

## Installation

Requires Go 1.20 or newer. Clone the repository:

```bash
git clone https://github.com/muhammadrauf786/Go-Correlation-ID-Tracer.git
cd Go-Correlation-ID-Tracer
go test ./tracer/... -v
```

The module path in `go.mod` is the local name `tracer_middleware`, so the package imports inside this repository as `tracer_middleware/tracer`. To reuse it in another project, copy the `tracer` package or rename the module to a resolvable path first.

## Usage

```go
package main

import (
    "fmt"
    "net/http"

    "tracer_middleware/tracer"
)

func main() {
    mux := http.NewServeMux()
    mux.HandleFunc("/checkout", func(w http.ResponseWriter, r *http.Request) {
        id := tracer.GetCorrelationID(r.Context())
        fmt.Printf("correlation_id=%s path=/checkout\n", id)
        fmt.Fprintln(w, "ok")
    })

    http.ListenAndServe(":8080", tracer.Middleware(mux))
}
```

```bash
curl -i http://localhost:8080/checkout
curl -i -H "X-Correlation-ID: order-8841-debug" http://localhost:8080/checkout
```

## Configuration

No configuration file or environment variables. The header name is the exported constant `tracer.HeaderCorrelationID` with value `X-Correlation-ID` and cannot be changed without editing the code.

## Testing

```bash
go test ./tracer/... -v
```

One test function covers generation when no header is sent, including the 32 character length and context and response equality, and propagation of a preset ID.

## Limitations

- Incoming IDs are trusted as-is: no length bound, no character validation, and duplicate headers resolve to the first value. At a public edge, generate your own ID or validate a bounded format before storing and logging a client supplied value.
- No outbound propagation helper. Your HTTP client code must copy the ID from context into downstream request headers, or the trace breaks at the first hop.
- No logging integration. Context storage does not enrich logs by itself, add `correlation_id` to your structured logger explicitly.
- The error from `crypto/rand.Read` is ignored, so a platform randomness failure would silently produce a repeated all zero ID.
- This is correlation, not distributed tracing. It has no spans, parent relationships, or W3C `traceparent` support. Use OpenTelemetry when you need timing and call structure.
- `GetCorrelationID` returns an empty string when no ID is present.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

MIT. See [LICENSE](LICENSE). Copyright holder as stated in the LICENSE file.

Maintainer: Muhammad Rauf. Related work: https://muhammadrauf.com/ai-solutions/
