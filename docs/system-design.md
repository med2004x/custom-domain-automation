# System Design

## Workflow States

- `pending_verification`: domain has been registered and a TXT token has been issued
- `verified`: ownership proof matched the expected TXT value
- `active`: canonical target record has been provisioned successfully

## Request Handling

The HTTP API uses the Go standard library router and JSON decoding with explicit validation. Request handlers stay thin and delegate all business rules to the service layer so the same logic is reachable from tests without network setup.

## Provider Boundary

`DNSProvider` defines:

- `LookupTXT`
- `UpsertTXT`
- `ProvisionTarget`

That contract is small enough to mock in tests and broad enough to support a real DNS provider client later.

## Operational Characteristics

The in-memory repository keeps the repo runnable without external services. It is intentionally isolated behind a repository interface so a database-backed implementation can replace it without rewriting handlers or poller logic.
