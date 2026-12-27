# Changelog

## [0.1.0] - 2026-12-27

Initial public release, published 2026-12-27.

Repository created: 2026-08-02. First commit committer date: 2026-06-29, which predates repository creation and is labelled here for honesty, not as the release date.

### Added

- Go correlation ID middleware: extract or generate X-Correlation-ID, context injection under a private key, response header echo
- Secure random 16 byte hex IDs from crypto/rand, and one test function covering generation and propagation
- Professional README and community files, with verified limitations including unvalidated incoming IDs and no outbound propagation helper
