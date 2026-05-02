"use client";

import { useEffect, useState } from "react";
import Link from "next/link";

// ─── Types ────────────────────────────────────────────────────────────────────
interface Incident {
  id: string;
  title: string;
  severity: "critical" | "high" | "medium" | "low";
  status: "open" | "investigating" | "resolved" | "postmortem";
  service_name: string;
  created_at: string;
  resolved_at?: string;
  responders?: { name: string }[];
}

interface DashboardStats {
  open_count: number;
  investigating_count: number;
  resolved_today: number;
  critical_count: number;
  avg_mtta_seconds: number | null;
  avg_mttr_seconds: number | null;
}

const API = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8088";

// ─── Helpers ──────────────────────────────────────────────────────────────────
function timeAgo(iso: string) {
  const diff = Date.now() - new Date(iso).getTime();
  const m = Math.floor(diff / 60000);
  if (m < 1) return "just now";
  if (m < 60) return `${m}m ago`;
  const h = Math.floor(m / 60);
  if (h < 24) return `${h}h ago`;
  return `${Math.floor(h / 24)}d ago`;
}

// ─── Sidebar ──────────────────────────────────────────────────────────────────
function Sidebar({ activeCount }: { activeCount: number }) {
  return (
    <nav className="sidebar">
      <div className="sidebar-logo">
        <h1>⚡ SignalRoom</h1>
        <p>Incident Coordination</p>
      </div>

      <Link href="/" className="nav-item active" id="nav-dashboard">
        <span>📊</span> Dashboard
      </Link>
      <Link href="/incidents/new" className="nav-item" id="nav-new-incident">
        <span>🚨</span> Declare Incident
        {activeCount > 0 && (
          <span className="badge badge--critical" style={{ marginLeft: "auto", fontSize: "0.65rem" }}>
            {activeCount}
          </span>
        )}
      </Link>
      <Link href="/settings" className="nav-item" id="nav-settings">
        <span>⚙️</span> Settings
      </Link>

      <div style={{ marginTop: "auto", padding: "16px 20px", borderTop: "1px solid var(--border)" }}>
        <div className="flex items-center gap-2">
          <span className="live-dot" />
          <span style={{ fontSize: "0.78rem", color: "var(--text-muted)" }}>Live</span>
        </div>
      </div>
    </nav>
  );
}

// ─── Stat Cards (API-backed) ─────────────────────────────────────────────────
function fmtSeconds(s: number | null) {
  if (s === null || s === undefined) return "—";
  if (s < 60) return `${s}s`;
  const m = Math.floor(s / 60);
  if (m < 60) return `${m}m`;
  const h = Math.floor(m / 60);
  return `${h}h ${m % 60}m`;
}

function StatCards({ stats }: { stats: DashboardStats | null }) {
  const s = stats;
  return (
    <div style={{ display: "grid", gridTemplateColumns: "repeat(3, 1fr) repeat(3, 1fr)", gap: 16, marginBottom: 28 }}>
      <div className="stat-card" style={{ gridColumn: "span 1" }}>
        <div className="stat-card__label">Active</div>
        <div className="stat-card__value" data-testid="stat-active" style={{ color: (s?.open_count ?? 0) > 0 ? "var(--severity-critical)" : "var(--text-primary)" }}>
          {s?.open_count ?? "—"}
        </div>
        <div className="stat-card__sub">Open incidents</div>
      </div>
      <div className="stat-card">
        <div className="stat-card__label">Investigating</div>
        <div className="stat-card__value" style={{ color: "var(--severity-medium)" }}>
          {s?.investigating_count ?? "—"}
        </div>
        <div className="stat-card__sub">In progress</div>
      </div>
      <div className="stat-card">
        <div className="stat-card__label">Resolved today</div>
        <div className="stat-card__value" style={{ color: "var(--severity-low)" }}>
          {s?.resolved_today ?? "—"}
        </div>
        <div className="stat-card__sub">Last 24 hours</div>
      </div>
      <div className="stat-card">
        <div className="stat-card__label">Critical active</div>
        <div className="stat-card__value" style={{ color: "var(--severity-critical)" }}>
          {s?.critical_count ?? "—"}
        </div>
        <div className="stat-card__sub">Severity: critical</div>
      </div>
      <div className="stat-card">
        <div className="stat-card__label">Avg MTTA</div>
        <div className="stat-card__value" style={{ color: "var(--accent)", fontSize: "1.4rem" }}>
          {fmtSeconds(s?.avg_mtta_seconds ?? null)}
        </div>
        <div className="stat-card__sub">Time to assign (30d)</div>
      </div>
      <div className="stat-card">
        <div className="stat-card__label">Avg MTTR</div>
        <div className="stat-card__value" style={{ color: "var(--accent)", fontSize: "1.4rem" }}>
          {fmtSeconds(s?.avg_mttr_seconds ?? null)}
        </div>
        <div className="stat-card__sub">Time to resolve (30d)</div>
      </div>
    </div>
  );
}

// ─── Incident Card ────────────────────────────────────────────────────────────
function IncidentCard({ incident }: { incident: Incident }) {
  return (
    <Link href={`/incidents/${incident.id}`} id={`incident-${incident.id}`}>
      <div
        className="card fade-in"
        data-testid={`incident-card-${incident.id}`}
        style={{
          cursor: "pointer",
          borderLeft: `3px solid var(--severity-${incident.severity})`,
        }}
      >
        <div className="flex items-center justify-between" style={{ marginBottom: 10 }}>
          <div className="flex items-center gap-2">
            <span className={`badge badge--${incident.severity}`}>
              {incident.severity === "critical" && <span className="pulse-critical">●</span>}
              {incident.severity}
            </span>
            <span className={`badge badge--${incident.status}`}>{incident.status}</span>
          </div>
          <span style={{ fontSize: "0.78rem", color: "var(--text-muted)" }}>
            {timeAgo(incident.created_at)}
          </span>
        </div>

        <h3 style={{ fontSize: "0.95rem", marginBottom: 4, color: "var(--text-primary)" }}>
          {incident.title}
        </h3>
        <p style={{ fontSize: "0.8rem", color: "var(--text-muted)" }}>
          {incident.service_name}
        </p>

        {incident.responders && incident.responders.length > 0 && (
          <div className="flex items-center gap-2" style={{ marginTop: 12 }}>
            <div className="presence-list">
              {incident.responders.slice(0, 4).map((r, i) => (
                <div key={i} className="avatar" title={r.name}>
                  {r.name.slice(0, 2).toUpperCase()}
                </div>
              ))}
            </div>
            <span style={{ fontSize: "0.75rem", color: "var(--text-muted)" }}>
              {incident.responders.length} responder{incident.responders.length !== 1 ? "s" : ""}
            </span>
          </div>
        )}
      </div>
    </Link>
  );
}

// ─── Page ─────────────────────────────────────────────────────────────────────
export default function DashboardPage() {
  const [incidents, setIncidents] = useState<Incident[]>([]);
  const [stats, setStats] = useState<DashboardStats | null>(null);
  const [loading, setLoading] = useState(true);
  const [filter, setFilter] = useState<string>("active");

  useEffect(() => {
    async function load() {
      try {
        const params = filter === "active" ? "?status=open&status=investigating" : "";
        const [incRes, statsRes] = await Promise.all([
          fetch(`${API}/api/v1/incidents${params}`),
          fetch(`${API}/api/v1/stats`),
        ]);
        if (incRes.ok) {
          const data = await incRes.json();
          setIncidents(data.incidents ?? []);
        }
        if (statsRes.ok) {
          setStats(await statsRes.json());
        }
      } catch {
        // API not running — show empty state
      } finally {
        setLoading(false);
      }
    }
    load();
    const timer = setInterval(load, 30000);
    return () => clearInterval(timer);
  }, [filter]);

  const activeCount = (stats?.open_count ?? 0) + (stats?.investigating_count ?? 0);

  return (
    <div className="layout">
      <Sidebar activeCount={activeCount} />

      <main className="main-content">
        {/* Header */}
        <div className="flex items-center justify-between" style={{ marginBottom: 28 }}>
          <div>
            <h1 style={{ fontSize: "1.4rem", marginBottom: 4 }}>Incident Dashboard</h1>
            <p style={{ fontSize: "0.85rem", color: "var(--text-muted)" }}>
              {new Date().toLocaleDateString("en-GB", { weekday: "long", year: "numeric", month: "long", day: "numeric" })}
            </p>
          </div>
          <Link href="/incidents/new">
            <button className="btn btn--primary" id="btn-declare-incident">
              🚨 Declare Incident
            </button>
          </Link>
        </div>

        {/* Stats */}
        <StatCards stats={stats} />

        {/* Filter bar */}
        <div className="flex items-center gap-2" style={{ marginBottom: 20 }}>
          {["active", "all", "resolved"].map((f) => (
            <button
              key={f}
              id={`filter-${f}`}
              className={`btn btn--sm ${filter === f ? "btn--primary" : "btn--ghost"}`}
              onClick={() => setFilter(f)}
            >
              {f.charAt(0).toUpperCase() + f.slice(1)}
            </button>
          ))}
          <div style={{ marginLeft: "auto", display: "flex", alignItems: "center", gap: 6 }}>
            <span className="live-dot" />
            <span style={{ fontSize: "0.78rem", color: "var(--text-muted)" }}>Live updates</span>
          </div>
        </div>

        {/* Incident list */}
        {loading ? (
          <div className="empty-state">
            <div className="empty-state__icon">⏳</div>
            <div className="empty-state__title">Loading incidents...</div>
          </div>
        ) : incidents.length === 0 ? (
          <div className="empty-state">
            <div className="empty-state__icon">✅</div>
            <div className="empty-state__title">All clear — no active incidents</div>
            <p style={{ fontSize: "0.85rem" }}>Incidents will appear here when alerts fire.</p>
          </div>
        ) : (
          <div style={{ display: "flex", flexDirection: "column", gap: 12 }}>
            {incidents.map((inc) => (
              <IncidentCard key={inc.id} incident={inc} />
            ))}
          </div>
        )}
      </main>
    </div>
  );
}
