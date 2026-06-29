# Go Correlation ID Tracer Middleware

![License](https://img.shields.io/badge/license-MIT-blue.svg)

This repository implements a lightweight **Correlation ID Tracer Middleware** in Go. In microservices and complex AI routing architectures, tracing a single user's request through multiple backend nodes is critical for debugging and observability. This middleware extracts incoming `X-Correlation-ID` headers or securely generates a new one, injecting it into both the `context.Context` and the outbound HTTP response.

> **White-Hat Educational Disclaimer:** This tool is purely for educational backend engineering and complies fully with GitHub's Terms of Service and Community Guidelines. 

## Features
- **Context Injection:** Securely stores the trace ID in a custom unexported `contextKey` to prevent namespace collisions.
- **Header Propagation:** Echoes the Correlation ID back in the HTTP response headers.
- **Secure Generation:** Uses `crypto/rand` to generate cryptographically unguessable 16-byte hex traces.

## Setup & Testing
This project requires Go 1.20+.

```bash
# Run tests
go test ./tracer/... -v
```

## License
MIT License. See the `LICENSE` file for details.
