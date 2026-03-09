# Custom Domain Automation

Custom Domain Automation manages the domain verification and provisioning path that sits between a tenant-facing onboarding flow and the DNS platform that ultimately serves production traffic. It packages the operational steps into one service so domain state, verification evidence, and provisioning progress stay consistent.

## Problem Statement
Custom domains usually fail in the handoff between application onboarding and DNS ownership validation. Teams end up checking TXT records manually, provisioning target records out of band, and losing track of which domains are safe to activate. This repository solves that by treating verification and provisioning as a stateful workflow with a dedicated polling loop and explicit status transitions.

## Architecture
See [`docs/diagrams/architecture.mmd`](docs/diagrams/architecture.mmd).

## Key Design Decisions
- A DNS provider interface isolates the provisioning workflow from any specific registrar or API vendor.
- Verification is driven by a worker loop so the same status flow works for synchronous demos and asynchronous real providers.
- Domains carry their verification token and target value in persisted state so operators can recover the workflow without replaying requests.
- The service exposes both customer-facing and operator-facing endpoints to reduce shell-driven support work.
- Readiness reflects whether the poller is active, not just whether the HTTP process is running.

## Tech Stack
- Go `1.25`
- `github.com/rs/zerolog` `v1.34.0`
- Docker Compose `v2`
- Alpine `3.21`

## How It Works
`POST /domains` registers a requested hostname, generates a TXT verification token, and returns the DNS proof the customer must publish. For local runs the mock provider can receive the proof through `POST /domains/{id}/dns-proof`. A background poller checks the provider for the expected TXT record, marks the domain as verified when the record matches, then provisions the canonical CNAME target and moves the domain to `active`. Operators can inspect current state through `GET /domains` and `GET /domains/{id}` while `GET /readyz` reports whether the poller loop is healthy.

## Scalability Model
The HTTP layer is stateless apart from the in-memory repository used in this demo, so the first scale bottleneck is shared state rather than request volume. In a production deployment the same service layer would sit on durable storage and the poller could be sharded by domain hash or split into queue-backed workers if verification volume grows.

## Running Locally
```bash
go test ./...
docker compose up --build
```

Verify the workflow:

```bash
curl http://localhost:8090/healthz
curl -X POST http://localhost:8090/domains -H "Content-Type: application/json" -d '{"tenant_id":"tenant-atlas","hostname":"shop.atlas.example"}'
curl -X POST http://localhost:8090/domains/domain_0001/dns-proof -H "Content-Type: application/json" -d '{"value":"verify-domain_0001-shop-atlas-example"}'
curl http://localhost:8090/domains/domain_0001
```

## Configuration
- `APP_PORT`: HTTP port exposed by the automation service.
- `LOG_LEVEL`: zerolog log level.
- `POLL_INTERVAL_SECONDS`: cadence for verification checks against the DNS provider.
- `PROVISION_TARGET`: canonical CNAME target assigned when a domain becomes active.

## API Reference or CLI Usage
Register a domain:

```bash
curl -X POST http://localhost:8090/domains \
  -H "Content-Type: application/json" \
  -d '{"tenant_id":"tenant-atlas","hostname":"shop.atlas.example"}'
```

List tracked domains:

```bash
curl http://localhost:8090/domains
```

Inject local DNS proof for the mock provider:

```bash
curl -X POST http://localhost:8090/domains/domain_0001/dns-proof \
  -H "Content-Type: application/json" \
  -d '{"value":"verify-domain_0001-shop-atlas-example"}'
```

## Tests
```bash
go test ./...
```

The suite covers the verification-to-activation transition and HTTP-level request validation.

## License
MIT
