# ADR-003: SSE for Timeline, WebSocket for Presence

**Date**: 2026-05-02
**Status**: Accepted

## Context

The incident room requires two types of real-time communication:
1. **Timeline updates** — server pushes new updates to all room viewers
2. **Presence** — who is currently in the room (join/leave events)

Both need to work through reverse proxies (nginx, Caddy) without extra config.

## Decision

Use **Server-Sent Events (SSE)** for the incident timeline stream and **WebSocket** for presence.

### Why SSE for timeline?

- Unidirectional (server → client) — matches the append-only timeline model
- Survives proxy reconnection automatically (EventSource auto-reconnects)
- No upgrade handshake — simpler to implement and debug
- Gin has built-in SSE support (`c.SSEvent`, `c.Stream`)

### Why WebSocket for presence?

- Bidirectional — the client needs to send a disconnect intent
- More natural for ephemeral state (connection = presence)
- Future use: typing indicators, reactions

## Consequences

**Positive**
- Each protocol is matched to the communication pattern it suits best
- SSE is lighter and more proxy-friendly than WebSocket for one-way streams
- WebSocket provides the foundation for future interactive features

**Negative**
- Two connection types to manage per room
- Browser limits on concurrent SSE connections per origin (mitigated by HTTP/2 multiplexing)

## Alternatives Considered

- **WebSocket only**: Would work, but all clients sending pings adds complexity
- **Polling**: Too much DB load at scale; bad UX (visible delay)
- **Long-polling**: Awkward with Go and Gin; SSE is strictly better
