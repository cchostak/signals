"use client";

import { useEffect, useState } from "react";
import { useParams } from "next/navigation";
import Link from "next/link";

const API = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8088";

interface Incident {
  id: string;
  title: string;
  severity: string;
  status: string;
  service_name: string;
  created_at: string;
  resolved_at?: string;
  updates: {
    author_name: string;
    body: string;
    kind: string;
    timestamp: string;
  }[];
  responders: { name: string; role: string }[];
}

function fmtDuration(start: string, end?: string) {
  const from = new Date(start).getTime();
  const to = end ? new Date(end).getTime() : Date.now();
  const mins = Math.floor((to - from) / 60000);
  if (mins < 60) return `${mins}m`;
  const h = Math.floor(mins / 60);
  const m = mins % 60;
  return m > 0 ? `${h}h ${m}m` : `${h}h`;
}

export default function PostmortemPage() {
  const { id } = useParams() as { id: string };
  const [incident, setIncident] = useState<Incident | null>(null);
  const [loading, setLoading] = useState(true);
  const [exporting, setExporting] = useState(false);

  useEffect(() => {
    fetch(`${API}/api/v1/incidents/${id}`)
      .then((r) => r.json())
      .then(setIncident)
      .catch(() => {})
      .finally(() => setLoading(false));
  }, [id]);

  async function exportMarkdown() {
    setExporting(true);
    try {
      const res = await fetch(`${API}/api/v1/incidents/${id}/postmortem`, { method: "POST" });
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url;
      a.download = `postmortem-${id.slice(0, 8)}.md`;
      a.click();
      URL.revokeObjectURL(url);
    } finally {
      setExporting(false);
    }
  }

  if (loading) {
    return <div className="empty-state" style={{ height: "100vh" }}><div className="empty-state__icon">⏳</div></div>;
  }
  if (!incident) {
    return (
      <div className="empty-state" style={{ height: "100vh" }}>
        <div className="empty-state__title">Incident not found</div>
        <Link href="/" className="btn btn--ghost btn--sm">← Dashboard</Link>
      </div>
    );
  }

  return (
    <div style={{ minHeight: "100vh", background: "var(--bg-base)" }}>
      {/* Header */}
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
        <Link href={`/incidents/${id}`} style={{ color: "var(--text-muted)", fontSize: "0.85rem" }}>← Room</Link>
        <div style={{ width: 1, height: 18, background: "var(--border)" }} />
        <span style={{ fontSize: "0.9rem", flex: 1 }}>📄 Postmortem Draft</span>
        <button
          id="btn-export-md"
          className="btn btn--primary"
          onClick={exportMarkdown}
          disabled={exporting}
        >
          {exporting ? "Exporting..." : "⬇ Download .md"}
        </button>
      </header>

      {/* Preview */}
      <div style={{ maxWidth: 800, margin: "0 auto", padding: "40px 24px" }}>
        {/* Meta */}
        <div className="card" style={{ marginBottom: 28 }}>
          <div style={{ display: "grid", gridTemplateColumns: "repeat(3, 1fr)", gap: 24 }}>
            <div>
              <div style={{ fontSize: "0.72rem", color: "var(--text-muted)", textTransform: "uppercase", letterSpacing: "0.07em", marginBottom: 4 }}>Service</div>
              <div style={{ fontWeight: 600 }}>{incident.service_name}</div>
            </div>
            <div>
              <div style={{ fontSize: "0.72rem", color: "var(--text-muted)", textTransform: "uppercase", letterSpacing: "0.07em", marginBottom: 4 }}>Duration</div>
              <div style={{ fontWeight: 600 }}>{fmtDuration(incident.created_at, incident.resolved_at)}</div>
            </div>
            <div>
              <div style={{ fontSize: "0.72rem", color: "var(--text-muted)", textTransform: "uppercase", letterSpacing: "0.07em", marginBottom: 4 }}>Severity</div>
              <span className={`badge badge--${incident.severity}`}>{incident.severity}</span>
            </div>
          </div>
        </div>

        {/* Rendered postmortem preview */}
        <div className="card" style={{ fontFamily: "var(--font-mono)", fontSize: "0.85rem", lineHeight: 1.8, color: "var(--text-secondary)" }}>
          <h1 style={{ fontSize: "1.3rem", color: "var(--text-primary)", marginBottom: 8, fontFamily: "var(--font-sans)" }}>
            Postmortem: {incident.title}
          </h1>
          <p style={{ marginBottom: 24 }}>
            <strong>Date:</strong> {new Date(incident.created_at).toLocaleDateString()} &nbsp;·&nbsp;
            <strong>Duration:</strong> {fmtDuration(incident.created_at, incident.resolved_at)} &nbsp;·&nbsp;
            <strong>Severity:</strong> {incident.severity}
          </p>

          <h2 style={{ fontSize: "1rem", color: "var(--text-primary)", marginBottom: 8, fontFamily: "var(--font-sans)" }}>Impact</h2>
          <p style={{ marginBottom: 24, color: "var(--text-muted)", fontStyle: "italic" }}>
            TODO: Describe user-facing impact.
          </p>

          <h2 style={{ fontSize: "1rem", color: "var(--text-primary)", marginBottom: 12, fontFamily: "var(--font-sans)" }}>Timeline</h2>
          <div style={{ marginBottom: 24 }}>
            {incident.updates?.length === 0 ? (
              <p style={{ color: "var(--text-muted)", fontStyle: "italic" }}>No updates recorded.</p>
            ) : (
              <table style={{ width: "100%", borderCollapse: "collapse" }}>
                <thead>
                  <tr style={{ borderBottom: "1px solid var(--border)" }}>
                    <th style={{ textAlign: "left", padding: "6px 12px 6px 0", color: "var(--text-muted)", fontWeight: 600, fontSize: "0.78rem" }}>Time</th>
                    <th style={{ textAlign: "left", padding: "6px 12px", color: "var(--text-muted)", fontWeight: 600, fontSize: "0.78rem" }}>Author</th>
                    <th style={{ textAlign: "left", padding: "6px 0", color: "var(--text-muted)", fontWeight: 600, fontSize: "0.78rem" }}>Event</th>
                  </tr>
                </thead>
                <tbody>
                  {incident.updates?.map((u, i) => (
                    <tr key={i} style={{ borderBottom: "1px solid var(--border)" }}>
                      <td style={{ padding: "8px 12px 8px 0", color: "var(--text-muted)", whiteSpace: "nowrap" }}>
                        {new Date(u.timestamp).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })} UTC
                      </td>
                      <td style={{ padding: "8px 12px" }}>{u.author_name}</td>
                      <td style={{ padding: "8px 0" }}>{u.body}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </div>

          <h2 style={{ fontSize: "1rem", color: "var(--text-primary)", marginBottom: 8, fontFamily: "var(--font-sans)" }}>Root Cause</h2>
          <p style={{ marginBottom: 24, color: "var(--text-muted)", fontStyle: "italic" }}>
            TODO: Describe the root cause.
          </p>

          <h2 style={{ fontSize: "1rem", color: "var(--text-primary)", marginBottom: 8, fontFamily: "var(--font-sans)" }}>Action Items</h2>
          <p style={{ marginBottom: 24, color: "var(--text-muted)", fontStyle: "italic" }}>
            ☐ TODO: Add follow-up action items.
          </p>

          <h2 style={{ fontSize: "1rem", color: "var(--text-primary)", marginBottom: 8, fontFamily: "var(--font-sans)" }}>Lessons Learned</h2>
          <p style={{ color: "var(--text-muted)", fontStyle: "italic" }}>
            TODO: What did we learn?
          </p>
        </div>

        <div style={{ marginTop: 24, display: "flex", justifyContent: "flex-end" }}>
          <button id="btn-export-md-bottom" className="btn btn--primary" onClick={exportMarkdown} disabled={exporting}>
            {exporting ? "Exporting..." : "⬇ Download Postmortem .md"}
          </button>
        </div>
      </div>
    </div>
  );
}
