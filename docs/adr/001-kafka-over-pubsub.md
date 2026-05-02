# ADR-001: Kafka as the Event Backbone

**Date**: 2026-05-02
**Status**: Accepted
**Author**: SignalRoom Team

## Context

SignalRoom needs a durable, replayable event log for incident lifecycle events so that:
- Multiple consumers (API, Flink, future integrations) can read the same events independently
- Events are never lost even if a consumer is temporarily down
- Flink jobs can replay history to rebuild state after a restart

## Decision

Use **Apache Kafka** (via Confluent Platform) as the event backbone for all SignalRoom events.

## Consequences

**Positive**
- Durable, ordered, replayable event log per topic partition
- Natural fit for Flink as a streaming source/sink
- Decouples producers (API) from consumers (Flink, SSE fanout)
- Kafka UI gives free dev observability

**Negative**
- Requires Zookeeper (or KRaft mode) — adds container overhead
- CGO dependency (`librdkafka`) complicates Go cross-compilation
- Overkill for a single-node install; can swap for NATS or Redis Streams for simpler deployments

## Alternatives Considered

- **Redis Streams**: Simpler, lower ops overhead, but no Flink native connector
- **NATS JetStream**: Lightweight, but smaller ecosystem and less Flink integration
- **PostgreSQL LISTEN/NOTIFY**: Zero infra, but not suitable for Flink windowing
