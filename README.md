GitHub Webhooker

A minimal, production-style GitHub webhook receiver written in Go.

The service securely receives GitHub webhooks, verifies their authenticity, routes events, and processes them asynchronously using channels and workers. push events are persisted to a file in an idempotent way.

⸻

Features
	•	HTTP webhook endpoint (/webhook)
	•	HMAC SHA-256 signature verification (X-Hub-Signature-256)
	•	Event routing (ping, push)
	•	Minimal JSON parsing (only required fields)
	•	Asynchronous processing with buffered channels
	•	Idempotent handling using X-GitHub-Delivery
	•	Graceful shutdown (SIGINT / SIGTERM)
	•	Append-only file persistence (JSON Lines)

⸻

Architecture

GitHub
  ↓ HTTPS POST
HTTP Handler
  - validate method
  - read raw body
  - verify signature
  - route event
  - enqueue PushEvent
  ↓
Buffered Channel
  ↓
Worker
  - deduplicate by delivery ID
  - write event to file

Key principles:
	•	Handlers stay fast and non-blocking
	•	Business effects happen asynchronously
	•	Side effects are isolated in workers

⸻

Project Structure

cmd/server/
  main.go              # composition root, lifecycle, shutdown

internal/handler/
  webhook.go           # HTTP handler (ServeHTTP)

internal/github/
  signature.go         # HMAC verification logic

internal/workers/
  workers.go       # async worker + idempotency + file write


⸻

Configuration

Environment variables:

Variable	Description	Default
HTTP_ADDR	HTTP listen address	:8080
GITHUB_WEBHOOK_SECRET	Shared webhook secret	required


⸻

Running Locally

1. Set webhook secret

export GITHUB_WEBHOOK_SECRET="your-secret"

2. Run the server

go run ./cmd/server

The server listens on :8080.

⸻

Exposing the Server (for GitHub)

GitHub cannot send webhooks to localhost.
Use a tunnel such as ngrok:

ngrok http 8080

⸻

Output

Processed push events are written to an append-only file:

push_events.log

Format: JSON Lines (one event per line)

Example:

{"delivery_id":"...","repository":"repo","pusher":"user","commits_count":2}

Duplicate deliveries (retries) are ignored.

⸻

Why This Design
	•	Security: raw body + HMAC verification
	•	Reliability: buffered queue absorbs bursts
	•	Correctness: idempotency via delivery ID
	•	Maintainability: clear separation of concerns
	•	Production mindset: graceful shutdown, logging


Possible Extensions
	•	Persistent idempotency (Redis / DB)
	•	Configurable output path
	•	Metrics endpoint
	•	Multiple workers with single writer pattern

⸻

Author Notes

Built as a learning and portfolio project to practice:
	•	Go HTTP internals
	•	Concurrency with channels
	•	Webhook security patterns
	•	Backend service design
