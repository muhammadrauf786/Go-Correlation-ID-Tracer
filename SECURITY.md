# Security Policy

Supported version: v0.1.0, the initial public release.

Known trust limit: incoming X-Correlation-ID values are accepted without length or character validation and are echoed in the response. Do not deploy this middleware at a public edge as the only control over log content. Generate IDs at the boundary or validate a bounded format first, as described in the README limitations. Report security concerns privately through https://muhammadrauf.com/ai-solutions/ with a minimal reproduction.
