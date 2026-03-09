# Architecture

The service has three runtime parts:

- HTTP API for registration, inspection, and local proof injection
- Domain workflow service that owns state transitions
- DNS provider adapter used by the poller to verify ownership and provision target records

The demo provider is an in-memory adapter so the full workflow remains self-contained. The boundaries are still shaped like a real production system: the service never reaches into provider internals directly and all DNS actions go through the `DNSProvider` interface.

The poller wakes on a fixed interval, scans tracked domains, validates the ownership TXT record, and provisions a canonical target record once the proof is present. Readiness depends on the poller heartbeat so operators can distinguish a healthy process from a stalled control loop.
