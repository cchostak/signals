# SignalRoom API Reference

Base URL: `http://localhost:8088`

All request/response bodies are `application/json`.
Error responses use the shape: `{ "error": "...", "code": "...", "details": ... }`.

---

## Health

### `GET /health`
Returns API health status.

**Response 200**
```json
{ "status": "ok" }
```

---

## Incidents

### `POST /api/v1/incidents`
Declare a new incident.

**Request body**
```json
{
  "title": "Elevated 5xx errors on checkout-api",
  "service_name": "checkout-api",
  "severity": "critical"
}
```
`severity` ∈ `critical | high | medium | low`

**Response 201** — `Incident` object

---

### `GET /api/v1/incidents`
List incidents with optional filters.

**Query params**
| Param | Type | Example |
|---|---|---|
| `status` | string | `open`, `investigating`, `resolved` |
| `severity` | string | `critical` |
| `service` | string | `checkout-api` (partial match) |
| `limit` | int | `50` (max 200) |
| `offset` | int | `0` |

**Response 200**
```json
{ "incidents": [...], "total": 3 }
```

---

### `GET /api/v1/incidents/:id`
Get a single incident with full timeline and responders.

**Response 200** — `Incident` with `updates[]` and `responders[]`

**Response 404** — `{ "error": "incident not found" }`

---

### `PATCH /api/v1/incidents/:id`
Update incident severity, status, or title.

**Request body** (all fields optional)
```json
{
  "severity": "high",
  "status": "investigating",
  "title": "Updated title"
}
```
`status` ∈ `open | investigating | resolved | postmortem`

**Response 200** — updated `Incident`

---

### `POST /api/v1/incidents/:id/updates`
Append a timeline update.

**Request body**
```json
{
  "body": "Rolled back deployment b42c3d",
  "kind": "note",
  "visibility": "internal"
}
```
- `kind` ∈ `note | status_change | alert | deploy | owner_change`
- `visibility` ∈ `internal | public` — `public` updates appear on the status page

**Response 201** — `IncidentUpdate`

---

### `POST /api/v1/incidents/:id/responders`
Assign a responder to an incident.

**Request body**
```json
{
  "user_id": "uuid",
  "name": "Alice Smith",
  "email": "alice@example.com",
  "role": "lead"
}
```
`role` ∈ `lead | support` (default: `support`)

**Response 201** — `Responder`

---

### `DELETE /api/v1/incidents/:id/responders/:uid`
Remove a responder.

**Response 204**

---

### `GET /api/v1/incidents/:id/stream`
Server-Sent Events stream for live incident updates.

**Headers**
```
Content-Type: text/event-stream
Cache-Control: no-cache
```

**Events**
| Event | Data |
|---|---|
| `snapshot` | Full `Incident` object (sent immediately on connect) |
| `presence` | `[{ "user_id": "...", "name": "..." }]` |
| `ping` | Unix timestamp (keepalive, every 25s) |

---

### `POST /api/v1/incidents/:id/postmortem`
Generate and download a markdown postmortem.

**Response 200** — `text/markdown` file attachment

---

### `GET /api/v1/incidents/:id/metrics`
Get MTTA/MTTR data for a specific incident (written by Flink).

**Response 200**
```json
{
  "incident_id": "uuid",
  "mtta_seconds": 420,
  "mttr_seconds": 5400,
  "alert_count": 7
}
```

---

## Dashboard Stats

### `GET /api/v1/stats`
System-wide incident health summary.

**Response 200**
```json
{
  "open_count": 2,
  "investigating_count": 1,
  "resolved_today": 3,
  "critical_count": 1,
  "avg_mtta_seconds": 480,
  "avg_mttr_seconds": 3600
}
```

---

## WebSocket

### `GET /ws/room/:id`
WebSocket endpoint for live presence in an incident room.

**Query params**
| Param | Description |
|---|---|
| `user_id` | Authenticated user ID |
| `name` | Display name |

**Incoming message types**
```json
{ "type": "presence", "payload": [{ "user_id": "...", "name": "..." }] }
{ "type": "ping", "payload": 1714000000 }
```

---

## Webhooks

All webhook endpoints accept `POST` with `Content-Type: application/json`.

### `POST /webhooks/prometheus`
Ingest Prometheus Alertmanager webhook.

**Payload**
```json
{
  "version": "4",
  "alerts": [{
    "status": "firing",
    "labels": { "alertname": "HighErrorRate", "service": "checkout-api", "severity": "critical" },
    "annotations": { "summary": "Error rate exceeded 10%" }
  }]
}
```

**Response 200** `{ "ingested": 1 }`

---

### `POST /webhooks/grafana`
Ingest Grafana alert state change.

**Response 200** `{ "alert_id": "uuid" }`

---

### `POST /webhooks/sentry`
Ingest Sentry issue event.

**Response 200** `{ "alert_id": "uuid" }`

---

### `POST /webhooks/github`
Ingest GitHub deployment event.

**Response 200** `{ "alert_id": "uuid" }`

---

### `POST /webhooks/custom`
Generic alert in canonical format:
```json
{
  "service": "my-service",
  "severity": "high",
  "symptom": "latency_spike",
  "summary": "p99 latency > 2s"
}
```

**Response 200** `{ "accepted": true }`

---

## Public Status Page

### `GET /status/:slug`
Public-facing status for an incident (no auth required).

**Response 200**
```json
{
  "incident": {
    "title": "...", "status": "investigating",
    "severity": "critical", "service": "checkout-api",
    "created_at": "...", "resolved_at": null
  },
  "updates": [
    { "body": "We are investigating elevated API errors.", "timestamp": "..." }
  ]
}
```

---

## Data Types

### Incident
```typescript
{
  id: string           // UUID
  title: string
  severity: "critical" | "high" | "medium" | "low"
  status: "open" | "investigating" | "resolved" | "postmortem"
  service_name: string
  slug: string         // URL-safe identifier for status page
  created_at: string   // ISO 8601
  updated_at: string
  resolved_at?: string
  responders?: Responder[]
  updates?: IncidentUpdate[]
}
```

### IncidentUpdate
```typescript
{
  id: string
  incident_id: string
  author_id: string
  author_name: string
  body: string
  kind: "note" | "status_change" | "alert" | "deploy" | "owner_change"
  visibility: "internal" | "public"
  timestamp: string
}
```

### Responder
```typescript
{
  id: string
  incident_id: string
  user_id: string
  name: string
  email: string
  role: "lead" | "support"
  joined_at: string
}
```
