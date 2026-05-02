import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Status",
  description: "Live service status and incident updates.",
};

interface Update {
  id: string;
  body: string;
  visibility: string;
  timestamp: string;
  author_name: string;
}

interface StatusData {
  incident: {
    title: string;
    status: string;
    severity: string;
    service: string;
    created_at: string;
    resolved_at?: string;
  };
  updates: Update[];
}

const API = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8088";

async function getStatus(slug: string): Promise<StatusData | null> {
  try {
    const res = await fetch(`${API}/status/${slug}`, { next: { revalidate: 30 } });
    if (!res.ok) return null;
    return res.json();
  } catch {
    return null;
  }
}

function statusColor(status: string) {
  switch (status) {
    case "open": return "var(--severity-critical)";
    case "investigating": return "var(--severity-medium)";
    case "resolved": return "var(--severity-low)";
    default: return "var(--text-secondary)";
  }
}

function statusLabel(status: string) {
  switch (status) {
    case "open": return "🔴 Incident Active";
    case "investigating": return "🟡 Investigating";
    case "resolved": return "🟢 Resolved";
    default: return status;
  }
}

export default async function StatusPage({ params }: { params: { slug: string } }) {
  const data = await getStatus(params.slug);

  return (
    <div style={{ minHeight: "100vh", background: "var(--bg-base)", padding: "48px 24px" }}>
      <div style={{ maxWidth: 680, margin: "0 auto" }}>
        {/* Header */}
        <div style={{ textAlign: "center", marginBottom: 48 }}>
          <p style={{ fontSize: "0.85rem", color: "var(--text-muted)", marginBottom: 8 }}>Status Page</p>
          <h1 style={{ fontSize: "1.8rem", marginBottom: 16 }}>
            {data ? data.incident.service : "Service Status"}
          </h1>

          {data ? (
            <div style={{
              display: "inline-flex",
              alignItems: "center",
              gap: 10,
              padding: "10px 24px",
              background: "var(--bg-surface)",
              border: `1px solid ${statusColor(data.incident.status)}`,
              borderRadius: "var(--radius-lg)",
              fontSize: "1rem",
              fontWeight: 600,
              color: statusColor(data.incident.status),
            }}>
              {statusLabel(data.incident.status)}
            </div>
          ) : (
            <div style={{
              display: "inline-flex",
              alignItems: "center",
              gap: 10,
              padding: "10px 24px",
              background: "var(--bg-surface)",
              border: "1px solid var(--severity-low)",
              borderRadius: "var(--radius-lg)",
              fontSize: "1rem",
              fontWeight: 600,
              color: "var(--severity-low)",
            }}>
              🟢 All Systems Operational
            </div>
          )}
        </div>

        {data ? (
          <>
            {/* Incident summary */}
            <div className="card" style={{ marginBottom: 24 }}>
              <h2 style={{ fontSize: "1.05rem", marginBottom: 8 }}>{data.incident.title}</h2>
              <p style={{ fontSize: "0.85rem", color: "var(--text-muted)" }}>
                Began {new Date(data.incident.created_at).toLocaleString()}
                {data.incident.resolved_at && ` · Resolved ${new Date(data.incident.resolved_at).toLocaleString()}`}
              </p>
            </div>

            {/* Public updates */}
            <h2 style={{ fontSize: "1rem", marginBottom: 16, color: "var(--text-secondary)" }}>Updates</h2>

            {!data.updates || data.updates.length === 0 ? (
              <div className="card" style={{ textAlign: "center", color: "var(--text-muted)", padding: "40px" }}>
                No public updates yet.
              </div>
            ) : (
              <div className="timeline">
                {data.updates.map((u) => (
                  <div key={u.id} className="timeline-item" style={{ padding: "16px 0" }}>
                    <div className="timeline-dot" style={{ background: "var(--accent)" }} />
                    <div style={{ flex: 1 }}>
                      <p style={{ color: "var(--text-primary)", fontSize: "0.9rem", marginBottom: 4 }}>{u.body}</p>
                      <div className="timeline-meta">
                        {new Date(u.timestamp).toLocaleString()}
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </>
        ) : (
          <div className="card" style={{ textAlign: "center", padding: "48px" }}>
            <p style={{ color: "var(--text-muted)" }}>No active incidents. Everything is running normally.</p>
          </div>
        )}

        <div style={{ textAlign: "center", marginTop: 48, fontSize: "0.78rem", color: "var(--text-muted)" }}>
          Powered by <strong style={{ color: "var(--accent)" }}>SignalRoom</strong>
        </div>
      </div>
    </div>
  );
}
