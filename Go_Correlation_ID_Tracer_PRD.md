# Product Requirements Document (PRD)

**Project Title:** Go Custom Request Tracing (Go Correlation ID Tracer)
**Category:** Python & Go - Advanced AI & Custom Engines
**Target Audience:** Backend Engineers, DevOps.

## 1. Executive Summary & Objective
In distributed AI pipelines, tracking a single user request across multiple microservices is critical for debugging. This project builds a Go HTTP middleware that injects or propagates a `X-Correlation-ID` header. If the header doesn't exist, it generates a cryptographically secure random ID and attaches it to both the request context and the HTTP response.

## 2. Core Features & Capabilities
- **Correlation ID Generation:** Generates a secure random 16-byte hex string (32 chars) if no ID is provided.
- **Header Propagation:** Extracts incoming `X-Correlation-ID` headers to trace upstream requests.
- **Context Injection:** Stores the Correlation ID in the Go `context.Context` so downstream handlers can log it.
- **Response Injection:** Attaches the Correlation ID to the outgoing `http.ResponseWriter` headers.

## 3. Technical Specifications & Architecture
- **Language:** Go 1.20+
- **Key Packages:** `net/http`, `context`, `crypto/rand`, `encoding/hex`

### 3.1 Required Directory Structure
```text
Go_Correlation_ID_Tracer/
├── Go_Correlation_ID_Tracer_PRD.md
├── README.md
├── go.mod
├── .gitignore
├── LICENSE
├── tracer/
│   └── middleware.go
└── tracer/
    └── middleware_test.go
```

## 4. Organic Git & Anti-Bot Strategy
- **README Style:** Go Distributed Systems.
- **Commit Strategy:** 
  - `init Go correlation ID tracer middleware`
  - `implement secure random hex generator`
  - `add context and header injection logic`

## 5. Security & Edge Cases
- **Collision Resistance:** Uses `crypto/rand` instead of `math/rand` to ensure IDs are globally unique and unguessable.
- **Context Keys:** Uses a custom unexported type for the context key to prevent collisions with other middleware.
