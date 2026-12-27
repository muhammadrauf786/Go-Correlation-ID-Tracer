# Contributing

Thanks for your interest in the Go Correlation ID Tracer.

## Setup

- Go 1.20 or newer
- Clone the repo and run `go test ./tracer/... -v`

## Process

- Open an issue first for behaviour changes such as ID validation, configurable header names, or outbound propagation helpers.
- New behaviour needs a test with the exact header input and expected context and response values.
- Keep external dependencies at zero unless there is a strong reason.
- One focused change per pull request, with test output in the description.
