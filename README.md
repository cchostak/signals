# SignalRoom

> **Real-time incident coordination for small ops teams.**

SignalRoom helps small teams coordinate incidents without the overhead of enterprise tools like PagerDuty or Opsgenie. Every alert, decision, and update becomes an append-only event — giving you a live timeline, a public status page, and an automatic postmortem.

---

## Why SignalRoom?

During an outage, teams need clear answers to five questions:

| Question | SignalRoom feature |
|---|---|
| What is broken? | Live incident room with alert ingestion |
| Who is handling it? | Responder assignment + etcd-backed presence |
| What changed? | Kafka event timeline, deploy correlation |
| What do we tell users? | One-click public status page update |
| What happened minute by minute? | Auto-generated postmortem |

---

## Stack

| Layer | Technology |
|---|---|
| **API** | Go 1.22 + Gin |
| **Event backbone** | Apache Kafka (Confluent) |
| **Stream processing** | Apache Flink 1.19 (PyFlink) |
| **Live state** | etcd v3 |
| **Persistence** | PostgreSQL 16 |
| **Frontend** | Next.js 14 (App Router) |
| **Migrations** | Goose |

---

## Quickstart

### Prerequisites

- [Docker](https://docs.docker.com/get-docker/) + [Docker Compose](https://docs.docker.com/compose/install/)
- [Go 1.22+](https://go.dev/dl/) (for local API development)
- [Node.js 20+](https://nodejs.org/) (for local frontend development)

### Bring up the full local stack

```bash
git clone https://github.com/your-org/signalroom
cd signalroom
make up
```

This starts:
- **PostgreSQL** on `localhost:5432`
- **Kafka** on `localhost:9092` + **Kafka UI** on `localhost:8080`
- **etcd** on `localhost:2379`
- **Flink** Job Manager on `localhost:8081`
- **API** on `localhost:8088`
- **Web** on `localhost:3000`

### Seed with fake alerts

```bash
make seed
```

Sends a burst of fake Prometheus alerts to test Flink correlation and incident creation.

### Run tests

```bash
make test          # All tests (Go + Python)
make test-api      # Go API tests only
make test-flink    # Flink job unit tests only
```

---

## Architecture

```
Prometheus / Grafana / Sentry / GitHub
          │
          ▼  HTTP Webhook
    ┌─────────────┐
    │  Go Gin API  │──────────────────────────────┐
    └─────┬───────┘                               │
          │ Publish alert.received                │ Read/Watch
          ▼                                       ▼
    ┌──────────┐          ┌────────────────────────────┐
    │  Kafka   │◄─────────│  etcd (live state / locks) │
    └────┬─────┘          └────────────────────────────┘
         │                           ▲
         │ alert.received            │ SSE / WebSocket
         ▼                           │
    ┌───────────────┐         ┌──────────────┐
    │ Flink Correlator│        │ Next.js Web  │
    │  (dedup+group) │        │  (incident   │
    └───────┬───────┘        │   room)      │
            │                └──────────────┘
            │ incident.created / alert.correlated
            ▼
    ┌──────────┐    write    ┌────────────────┐
    │  Kafka   │────────────►│  PostgreSQL    │
    └──────────┘             │  (incidents,   │
                             │   updates,     │
                             │   responders)  │
                             └────────────────┘
```

---

## Directory Structure

```
signals/
├── api/          # Go + Gin backend
├── flink/        # Apache Flink streaming jobs (PyFlink)
├── web/          # Next.js 14 App Router frontend
├── deploy/       # Docker Compose + Kubernetes Helm charts
├── proto/        # Protobuf schemas for Kafka messages
├── scripts/      # Dev utilities (seed, export)
├── docs/         # Architecture docs + ADRs
└── Makefile      # Top-level convenience targets
```

See [`docs/architecture.md`](./docs/architecture.md) for a deeper dive.

---

## Kafka Topics

| Topic | Key | Description |
|---|---|---|
| `incident.created` | `incident_id` | New incident declared |
| `incident.updated` | `incident_id` | Severity/status changed |
| `incident.resolved` | `incident_id` | Incident resolved |
| `alert.received` | `service_name` | Inbound webhook normalized |
| `alert.correlated` | `incident_id` | Alert grouped to incident by Flink |
| `responder.joined` | `incident_id` | Responder assigned |
| `responder.left` | `incident_id` | Responder removed |
| `statuspage.published` | `slug` | Public update published |
| `deploy.detected` | `service_name` | GitHub deployment event |

---

## Webhook Integrations

| Source | Endpoint |
|---|---|
| Prometheus / Alertmanager | `POST /webhooks/prometheus` |
| Grafana | `POST /webhooks/grafana` |
| Sentry | `POST /webhooks/sentry` |
| GitHub | `POST /webhooks/github` |
| Generic | `POST /webhooks/custom` |

---

## Roadmap

- [x] Monorepo scaffold + Docker Compose
- [ ] Go API: incidents CRUD + PostgreSQL
- [ ] Webhook ingestion + Kafka publishing
- [ ] etcd live state + SSE/WebSocket room
- [ ] Flink alert correlator
- [ ] Next.js frontend: dashboard + incident room
- [ ] Public status page + postmortem export
- [ ] Slack/Discord bot integration
- [ ] AI-assisted incident summary
- [ ] On-call schedule lite

---

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md).

---

## License

MIT
