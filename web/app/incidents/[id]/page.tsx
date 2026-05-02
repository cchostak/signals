"use client";

import { useEffect, useRef, useState } from "react";
import { useParams } from "next/navigation";
import Link from "next/link";

const API = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8088";

interface Update {
  id: string;
  author_name: string;
  body: string;
  kind: "note" | "status_change" | "alert" | "deploy" | "owner_change";
  visibility: "internal" | "public";
  timestamp: string;
}

interface Responder {
  id: string;
  name: string;
  email: string;
  role: string;
}

interface Incident {
  id: string;
  title: string;
  severity: string;
  status: string;
  service_name: string;
  created_at: string;
  resolved_at?: string;
  updates: Update[];
  responders: Responder[];
}

function timeAgo(iso: string) {
  const diff = Date.now() - new Date(iso).getTime();
  const m = Math.floor(diff / 60000);
  if (m < 1) return "just now";
  if (m < 60) return `${m}m ago`;
  const h = Math.floor(m / 60);
  return h < 24 ? `${h}h ago` : `${Math.floor(h / 24)}d ago`;
}

function kindIcon(kind: string) {
  switch (kind) {
    case "alert": return "🚨";
    case "deploy": return "🚀";
    case "status_change": return "🔄";
    case "owner_change": return "👤";
    default: return "📝";
  }
}

export default function IncidentRoomPage() {
  const params = useParams();
  const id = params.id as string;

  const [incident, setIncident] = useState<Incident | null>(null);
  const [loading, setLoading] = useState(true);
  const [newUpdate, setNewUpdate] = useState("");
  const [visibility, setVisibility] = useState<"internal" | "public">("internal");
  const [posting, setPosting] = useState(false);
  const [liveMembers, setLiveMembers] = useState<{ name: string }[]>([]);
  const timelineRef = useRef<HTMLDivElement>(null);
  const eventSourceRef = useRef<EventSource | null>(null);

  // Load incident
  useEffect(() => {
    async function load() {
      try {
        const res = await fetch(`${API}/api/v1/incidents/${id}`);
        if (res.ok) setIncident(await res.json());
      } finally {
        setLoading(false);
      }
    }
    load();
  }, [id]);

  // SSE stream for live updates
  useEffect(() => {
    const es = new EventSource(`${API}/api/v1/incidents/${id}/stream`);
    eventSourceRef.current = es;

    es.addEventListener("snapshot", (e) => {
      try { setIncident(JSON.parse(e.data)); } catch {}
    });
    es.addEventListener("presence", (e) => {
      try { setLiveMembers(JSON.parse(e.data) ?? []); } catch {}
    });

    return () => es.close();
  }, [id]);

  // Auto-scroll timeline
  useEffect(() => {
    timelineRef.current?.scrollTo({ top: timelineRef.current.scrollHeight, behavior: "smooth" });
  }, [incident?.updates]);

  async function postUpdate() {
    if (!newUpdate.trim()) return;
    setPosting(true);
    try {
      await fetch(`${API}/api/v1/incidents/${id}/updates`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ body: newUpdate, kind: "note", visibility }),
      });
      setNewUpdate("");
      // Reload incident
      const res = await fetch(`${API}/api/v1/incidents/${id}`);
      if (res.ok) setIncident(await res.json());
    } finally {
      setPosting(false);
    }
  }

  async function changeStatus(status: string) {
    await fetch(`${API}/api/v1/incidents/${id}`, {
      method: "PATCH",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ status }),
    });
    const res = await fetch(`${API}/api/v1/incidents/${id}`);
    if (res.ok) setIncident(await res.json());
  }

  if (loading) {
    return (
      <div className="empty-state" style={{ height: "100vh" }}>
        <div className="empty-state__icon">⏳</div>
        <div className="empty-state__title">Loading incident room...</div>
      </div>
    );
  }

  if (!incident) {
    return (
      <div className="empty-state" style={{ height: "100vh" }}>
        <div className="empty-state__icon">❓</div>
        <div className="empty-state__title">Incident not found</div>
        <Link href="/" className="btn btn--ghost btn--sm">← Back to dashboard</Link>
      </div>
    );
  }

  const isResolved = incident.status === "resolved" || incident.status === "postmortem";

  return (
    <div style={{ minHeight: "100vh", background: "var(--bg-base)" }}>
      {/* Top bar */}
      <header style={{
        background: "var(--bg-surface)",
        borderBottom: "1px solid var(--border)",
        padding: "14px 28px",
        display: "flex",
        alignItems: "center",
        gap: 16,
        position: "sticky",
        top: 0,
        zIndex: 100,
      }}>
        <Link href="/" style={{ color: "var(--text-muted)", fontSize: "0.85rem" }}>← Dashboard</Link>
        <div style={{ width: 1, height: 18, background: "var(--border)" }} />
        <span className={`badge badge--${incident.severity}`}>{incident.severity}</span>
        <span className={`badge badge--${incident.status}`}>{incident.status}</span>
        <h2 style={{ fontSize: "1rem", flex: 1 }}>{incident.title}</h2>

        {/* Live presence */}
        <div className="flex items-center gap-2">
          <span className="live-dot" />
          <span style={{ fontSize: "0.78rem", color: "var(--text-muted)" }}>
            {liveMembers.length} watching
          </span>
          <div className="presence-list">
            {liveMembers.slice(0, 5).map((m, i) => (
              <div key={i} className="avatar" title={m.name}>
                {m.name?.slice(0, 2).toUpperCase() ?? "?"}
              </div>
            ))}
          </div>
        </div>

        {/* Actions */}
        {!isResolved && (
          <div className="flex gap-2">
            <button
              id="btn-mark-investigating"
              className="btn btn--ghost btn--sm"
              onClick={() => changeStatus("investigating")}
            >
              Investigating
            </button>
            <button
              id="btn-resolve"
              className="btn btn--sm"
              style={{ background: "var(--severity-low-bg)", color: "var(--severity-low)", border: "1px solid rgba(59,223,176,0.25)" }}
              onClick={() => changeStatus("resolved")}
            >
              ✓ Resolve
            </button>
          </div>
        )}

        <Link href={`/incidents/${id}/postmortem`}>
          <button id="btn-postmortem" className="btn btn--ghost btn--sm">📄 Postmortem</button>
        </Link>
      </header>

      <div style={{ display: "grid", gridTemplateColumns: "1fr 320px", gap: 0, height: "calc(100vh - 61px)" }}>
        {/* Main: Timeline */}
        <div style={{ display: "flex", flexDirection: "column", borderRight: "1px solid var(--border)" }}>
          {/* Timeline scroll area */}
          <div ref={timelineRef} style={{ flex: 1, overflowY: "auto", padding: "24px 28px" }}>
            <div className="timeline">
              {incident.updates?.length === 0 ? (
                <div className="empty-state">
                  <div className="empty-state__icon">📭</div>
                  <div className="empty-state__title">No updates yet</div>
                  <p style={{ fontSize: "0.82rem" }}>Add the first update below.</p>
                </div>
              ) : (
                incident.updates?.map((u) => (
                  <div key={u.id} className="timeline-item">
                    <div className={`timeline-dot timeline-dot--${u.kind}`} />
                    <div style={{ flex: 1 }}>
                      <div className="flex items-center gap-2" style={{ marginBottom: 4 }}>
                        <span style={{ fontSize: "0.85rem" }}>{kindIcon(u.kind)}</span>
                        <span style={{ fontSize: "0.85rem", fontWeight: 500 }}>{u.body}</span>
                        {u.visibility === "public" && (
                          <span className="badge badge--resolved" style={{ fontSize: "0.65rem" }}>public</span>
                        )}
                      </div>
                      <div className="timeline-meta">
                        {u.author_name} · {timeAgo(u.timestamp)}
                      </div>
                    </div>
                  </div>
                ))
              )}
            </div>
          </div>

          {/* Update composer */}
          {!isResolved && (
            <div style={{
              padding: "16px 28px",
              borderTop: "1px solid var(--border)",
              background: "var(--bg-surface)",
            }}>
              <textarea
                id="update-body"
                className="textarea"
                placeholder="Add an update, decision, or observation..."
                value={newUpdate}
                onChange={(e) => setNewUpdate(e.target.value)}
                style={{ minHeight: 80, marginBottom: 10, resize: "none" }}
                onKeyDown={(e) => {
                  if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) postUpdate();
                }}
              />
              <div className="flex items-center gap-2">
                <select
                  id="update-visibility"
                  className="select"
                  style={{ width: "auto", padding: "7px 12px" }}
                  value={visibility}
                  onChange={(e) => setVisibility(e.target.value as "internal" | "public")}
                >
                  <option value="internal">🔒 Internal</option>
                  <option value="public">🌐 Public (status page)</option>
                </select>
                <button
                  id="btn-post-update"
                  className="btn btn--primary"
                  onClick={postUpdate}
                  disabled={posting || !newUpdate.trim()}
                  style={{ marginLeft: "auto" }}
                >
                  {posting ? "Posting..." : "Post update"}
                </button>
              </div>
            </div>
          )}
        </div>

        {/* Sidebar: Responders + Meta */}
        <aside style={{ padding: "24px", overflowY: "auto", background: "var(--bg-surface)" }}>
          <div style={{ marginBottom: 24 }}>
            <h3 style={{ fontSize: "0.85rem", color: "var(--text-muted)", textTransform: "uppercase", letterSpacing: "0.07em", marginBottom: 12 }}>
              Service
            </h3>
            <span style={{ fontWeight: 600 }}>{incident.service_name}</span>
          </div>

          <div style={{ marginBottom: 24 }}>
            <h3 style={{ fontSize: "0.85rem", color: "var(--text-muted)", textTransform: "uppercase", letterSpacing: "0.07em", marginBottom: 12 }}>
              Started
            </h3>
            <span style={{ fontSize: "0.875rem" }}>
              {new Date(incident.created_at).toLocaleString()}
            </span>
          </div>

          <hr className="divider" />

          <div>
            <div className="flex items-center justify-between" style={{ marginBottom: 12 }}>
              <h3 style={{ fontSize: "0.85rem", color: "var(--text-muted)", textTransform: "uppercase", letterSpacing: "0.07em" }}>
                Responders
              </h3>
              <button id="btn-add-responder" className="btn btn--ghost btn--sm">+ Add</button>
            </div>

            {incident.responders?.length === 0 ? (
              <p style={{ fontSize: "0.82rem", color: "var(--text-muted)" }}>No responders assigned yet.</p>
            ) : (
              <div style={{ display: "flex", flexDirection: "column", gap: 10 }}>
                {incident.responders?.map((r) => (
                  <div key={r.id} className="flex items-center gap-10">
                    <div className="avatar">{r.name.slice(0, 2).toUpperCase()}</div>
                    <div>
                      <div style={{ fontSize: "0.875rem", fontWeight: 500 }}>{r.name}</div>
                      <div style={{ fontSize: "0.75rem", color: "var(--text-muted)" }}>{r.role}</div>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        </aside>
      </div>
    </div>
  );
}
