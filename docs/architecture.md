# SignalRoom — Architecture

## Overview

SignalRoom is a real-time incident coordination platform built on an event-driven, streaming-first architecture. Every meaningful action — alert fired, responder joined, status changed — becomes an immutable event in Kafka. Downstream consumers (Flink jobs, the API's SSE streams, the frontend) react to these events to provide live coordination without polling.

---

## Component Map

```
┌────────────────────────────────────────────────────────────────┐
│                        External Sources                         │
│   Prometheus  │  Grafana  │  Sentry  │  GitHub  │  Custom       │
└────────────────────────────────────────────────────────────────┘
         │
         │  HTTP POST /webhooks/*
         ▼
┌─────────────────────────────────────────────────────────────────┐
│                       Go Gin API (api/)                          │
│                                                                  │
│  ┌──────────────┐  ┌────────────────┐  ┌──────────────────────┐ │
│  │ Incident CRUD│  │ Webhook Ingest │  │  SSE / WebSocket     │ │
│  │ /api/v1/...  │  │ /webhooks/*    │  │  /stream  /ws/room/* │ │
│  └──────┬───────┘  └───────┬────────┘  └──────────────────────┘ │
└─────────┼──────────────────┼───────────────────────────────────┘
          │                  │
          │  Publish event    │  Publish alert.received
          ▼                  ▼
┌──────────────────────────────────────────────────────────────────┐
│                           Apache Kafka                            │
│                                                                  │
│  incident.created    incident.updated    incident.resolved        │
│  alert.received      alert.correlated    responder.joined         │
│  statuspage.published  deploy.detected                            │
└──────────────────────────────────────────────────────────────────┘
          │                  │
          │                  │  alert.received stream
          │                  ▼
          │       ┌─────────────────────────────┐
          │       │  Apache Flink (flink/)        │
          │       │                             │
          │       │  alert_correlator job:       │
          │       │  5-min window keyed by       │
          │       │  (service, symptom)          │
          │       │  → incident.created          │
          │       │                             │
          │       │  metrics_sink job:           │
          │       │  MTTA / MTTR aggregation     │
          │       └────────────┬────────────────┘
          │                    │ incident.created / alert.correlated
          │◄───────────────────┘
          │
          ├──────────────────────► PostgreSQL (persistence)
          │                        incidents, updates, responders,
          │                        alerts, incident_metrics
          │
          └──────────────────────► etcd (live ephemeral state)
                                   active incidents, room presence,
                                   incident lead locks
```

---

## Data Flow: Alert → Incident

1. **Ingest**: Grafana/Prometheus fires a webhook → `/webhooks/prometheus`
2. **Normalize**: `WebhookService` parses the payload into a canonical `Alert` struct
3. **Publish**: Alert is published to Kafka topic `alert.received`, keyed by `service_name`
4. **Correlate**: Flink `alert_correlator` job consumes `alert.received`, applies a 5-minute tumbling window grouped by `(service, symptom)`. If ≥2 alerts arrive in the window, it emits `incident.created` (or `alert.correlated` if an incident already exists)
5. **Persist**: A Kafka consumer in the API (or Flink itself) persists the correlated incident to PostgreSQL
6. **Live**: etcd marks the incident as active; the SSE stream pushes the snapshot to all connected clients
7. **Respond**: Team members join the incident room, the lead lock is set in etcd, updates are appended to the timeline

---

## Live Room Architecture

The incident room uses a dual-channel approach:

| Channel | Purpose | Implementation |
|---|---|---|
| **SSE** (`/api/v1/incidents/:id/stream`) | Incident timeline updates | Gin SSE + etcd Watch |
| **WebSocket** (`/ws/room/:id`) | Presence (who is in the room) | Gorilla WebSocket + etcd TTL keys |

Room members register in etcd with a TTL lease. If a browser tab closes without a clean disconnect, etcd automatically expires the key after 30 seconds. The SSE stream watches etcd for changes, so all clients see the updated presence list.

---

## PostgreSQL Schema

```
incidents          ← primary incident record
├── incident_updates  ← append-only timeline (internal + public)
├── responders        ← assigned team members
└── alerts            ← normalized inbound webhook payloads

incident_metrics   ← MTTA/MTTR aggregated by Flink
```

---

## Kafka Topics

| Topic | Producer | Consumer |
|---|---|---|
| `alert.received` | API (webhook ingest) | Flink correlator |
| `incident.created` | API, Flink | PostgreSQL writer, SSE fanout |
| `incident.updated` | API | SSE fanout |
| `incident.resolved` | API | SSE fanout, Flink metrics |
| `alert.correlated` | Flink | PostgreSQL writer |
| `responder.joined` | API | SSE fanout |
| `responder.left` | API | SSE fanout |
| `statuspage.published` | API | (future: CDN invalidation) |
| `deploy.detected` | API (GitHub webhook) | Flink correlation, SSE |

---

## etcd Key Namespace

```
/signalroom/
├── active_incidents/{incident_id}     → { id, title, severity }
├── incident/{incident_id}/
│   ├── lead                           → user name (TTL-based lock)
│   └── members/{user_id}             → RoomMember JSON (TTL-based)
```

---

## Architecture Decision Records

See `docs/adr/` for individual decisions:

- [ADR-001](./adr/001-kafka-over-pubsub.md) — Kafka as event backbone
- [ADR-002](./adr/002-etcd-for-live-state.md) — etcd for ephemeral coordination state
- [ADR-003](./adr/003-sse-primary-websocket-presence.md) — SSE for timeline, WebSocket for presence
- [ADR-004](./adr/004-pyflink-over-java.md) — PyFlink for faster iteration on job logic
