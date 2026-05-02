# ADR-002: etcd for Live Coordination State

**Date**: 2026-05-02
**Status**: Accepted

## Context

The incident room requires:
1. **Distributed locks** — only one person should hold "incident lead" at a time
2. **Ephemeral presence** — room members auto-expire when a browser tab closes
3. **Watch-based reactivity** — API nodes need to detect when presence changes without polling

## Decision

Use **etcd v3** for all ephemeral, coordination-critical state. Durable incident data lives in PostgreSQL; live state lives in etcd.

## Key patterns

- **TTL leases** for presence keys — expire automatically if the heartbeat stops
- **etcd Watch API** for reactive SSE fan-out
- **Prefix scans** (`/signalroom/incident/:id/members/`) to list all room members efficiently

## Consequences

**Positive**
- Strong consistency guarantees for locks and leadership
- Native TTL expiry — no cleanup jobs needed
- Watch API is perfect for driving SSE streams

**Negative**
- Adds etcd as an operational dependency
- etcd is RAM-intensive for large deployments
- Requires care with lease renewal (heartbeat loop)

## Alternatives Considered

- **Redis**: Simpler pub/sub, but pub/sub is fire-and-forget (no persistence). Would need Redis Streams for durability.
- **Zookeeper**: Battle-tested for locks but heavyweight; etcd has a better Go client
- **PostgreSQL advisory locks**: Works but requires polling — not reactive
