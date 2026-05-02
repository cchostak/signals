"use client";

import { useState } from "react";
import Link from "next/link";

const API = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8088";

const WEBHOOK_SOURCES = [
  {
    id: "prometheus",
    name: "Prometheus / Alertmanager",
    endpoint: "/webhooks/prometheus",
    icon: "🔥",
    description: "Ingest Alertmanager webhook notifications.",
    example: `{
  "version": "4",
  "alerts": [{
    "status": "firing",
    "labels": { "service": "my-api", "severity": "critical" },
    "annotations": { "summary": "Error rate high" }
  }]
}`,
  },
  {
    id: "grafana",
    name: "Grafana",
    endpoint: "/webhooks/grafana",
    icon: "📊",
    description: "Receive Grafana alert state changes.",
    example: `{
  "ruleName": "High latency",
  "state": "alerting",
  "message": "p99 > 2s",
  "evalMatches": [{ "tags": { "service": "my-api" } }]
}`,
  },
  {
    id: "sentry",
    name: "Sentry",
    endpoint: "/webhooks/sentry",
    icon: "🐛",
    description: "Ingest Sentry issue creation events.",
    example: `{
  "action": "created",
  "data": {
    "issue": {
      "title": "NullPointerException",
      "level": "error",
      "project": { "name": "my-api" }
    }
  }
}`,
  },
  {
    id: "github",
    name: "GitHub",
    endpoint: "/webhooks/github",
    icon: "🐙",
    description: "Correlate production deployments with incidents.",
    example: `{
  "action": "created",
  "deployment": { "environment": "production", "ref": "main" },
  "repository": { "name": "my-api" }
}`,
  },
];

function WebhookCard({ source, apiUrl }: { source: typeof WEBHOOK_SOURCES[0]; apiUrl: string }) {
  const [showExample, setShowExample] = useState(false);
  const [testing, setTesting] = useState(false);
  const [testResult, setTestResult] = useState<{ ok: boolean; msg: string } | null>(null);

  async function testWebhook() {
    setTesting(true);
    setTestResult(null);
    try {
      const res = await fetch(`${apiUrl}${source.endpoint}`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: source.example,
      });
      setTestResult({ ok: res.ok, msg: res.ok ? "✓ Webhook accepted" : `HTTP ${res.status}` });
    } catch {
      setTestResult({ ok: false, msg: "Could not reach API" });
    } finally {
      setTesting(false);
    }
  }

  return (
    <div className="card" style={{ display: "flex", flexDirection: "column", gap: 12 }}>
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-2">
          <span style={{ fontSize: "1.3rem" }}>{source.icon}</span>
          <div>
            <h3 style={{ fontSize: "0.95rem", marginBottom: 2 }}>{source.name}</h3>
            <p style={{ fontSize: "0.78rem", color: "var(--text-muted)" }}>{source.description}</p>
          </div>
        </div>
      </div>

      {/* Endpoint pill */}
      <div style={{
        background: "var(--bg-elevated)",
        border: "1px solid var(--border)",
        borderRadius: "var(--radius-sm)",
        padding: "6px 12px",
        fontFamily: "var(--font-mono)",
        fontSize: "0.8rem",
        color: "var(--accent)",
      }}>
        POST {apiUrl}{source.endpoint}
      </div>

      {/* Test result */}
      {testResult && (
        <div className={`badge badge--${testResult.ok ? "resolved" : "critical"}`} style={{ padding: "8px 12px", borderRadius: "var(--radius-sm)" }}>
          {testResult.msg}
        </div>
      )}

      <div className="flex gap-2">
        <button
          id={`btn-test-${source.id}`}
          className="btn btn--ghost btn--sm"
          onClick={() => setShowExample((v) => !v)}
        >
          {showExample ? "Hide" : "Show"} payload
        </button>
        <button
          id={`btn-send-${source.id}`}
          className="btn btn--primary btn--sm"
          onClick={testWebhook}
          disabled={testing}
          style={{ marginLeft: "auto" }}
        >
          {testing ? "Sending..." : "Send test"}
        </button>
      </div>

      {showExample && (
        <pre style={{
          background: "var(--bg-base)",
          border: "1px solid var(--border)",
          borderRadius: "var(--radius-sm)",
          padding: 14,
          fontSize: "0.75rem",
          color: "var(--text-secondary)",
          overflow: "auto",
          maxHeight: 200,
        }}>
          {source.example}
        </pre>
      )}
    </div>
  );
}

export default function SettingsPage() {
  const [apiUrl, setApiUrl] = useState(API);

  return (
    <div style={{ minHeight: "100vh", background: "var(--bg-base)" }}>
      {/* Header */}
      <header style={{
        background: "var(--bg-surface)",
        borderBottom: "1px solid var(--border)",
        padding: "16px 28px",
        display: "flex",
        alignItems: "center",
        gap: 16,
      }}>
        <Link href="/" style={{ color: "var(--text-muted)", fontSize: "0.85rem" }}>← Dashboard</Link>
        <div style={{ width: 1, height: 18, background: "var(--border)" }} />
        <h1 style={{ fontSize: "1.1rem" }}>⚙️ Settings</h1>
      </header>

      <div style={{ maxWidth: 900, margin: "0 auto", padding: "36px 24px" }}>
        {/* API URL */}
        <section style={{ marginBottom: 48 }}>
          <h2 style={{ fontSize: "1rem", marginBottom: 6 }}>API Connection</h2>
          <p style={{ fontSize: "0.85rem", color: "var(--text-muted)", marginBottom: 16 }}>
            The URL your frontend uses to reach the SignalRoom API.
          </p>
          <div className="flex gap-2" style={{ maxWidth: 480 }}>
            <input
              id="input-api-url"
              className="input"
              value={apiUrl}
              onChange={(e) => setApiUrl(e.target.value)}
              placeholder="http://localhost:8088"
            />
            <button
              id="btn-save-api-url"
              className="btn btn--primary"
              onClick={() => alert("API URL saved (localStorage not wired in scaffold — add persistence in P8)")}
            >
              Save
            </button>
          </div>
        </section>

        <hr className="divider" />

        {/* Webhook integrations */}
        <section style={{ marginTop: 36 }}>
          <h2 style={{ fontSize: "1rem", marginBottom: 6 }}>Webhook Integrations</h2>
          <p style={{ fontSize: "0.85rem", color: "var(--text-muted)", marginBottom: 24 }}>
            Configure external alert sources to send events to SignalRoom. Use the <strong>Send test</strong> button to verify each integration is working.
          </p>
          <div className="grid-2">
            {WEBHOOK_SOURCES.map((s) => (
              <WebhookCard key={s.id} source={s} apiUrl={apiUrl} />
            ))}
          </div>
        </section>

        <hr className="divider" style={{ marginTop: 48 }} />

        {/* Kafka topics reference */}
        <section style={{ marginTop: 36 }}>
          <h2 style={{ fontSize: "1rem", marginBottom: 16 }}>Kafka Topics</h2>
          <div className="card card--elevated">
            <table style={{ width: "100%", borderCollapse: "collapse", fontSize: "0.85rem" }}>
              <thead>
                <tr style={{ borderBottom: "1px solid var(--border)" }}>
                  <th style={{ textAlign: "left", padding: "8px 12px", color: "var(--text-muted)", fontWeight: 600 }}>Topic</th>
                  <th style={{ textAlign: "left", padding: "8px 12px", color: "var(--text-muted)", fontWeight: 600 }}>Producer</th>
                  <th style={{ textAlign: "left", padding: "8px 12px", color: "var(--text-muted)", fontWeight: 600 }}>Consumer</th>
                </tr>
              </thead>
              <tbody>
                {[
                  ["incident.created", "API / Flink", "SSE fanout, PG writer"],
                  ["incident.updated", "API", "SSE fanout"],
                  ["incident.resolved", "API", "SSE fanout, Flink metrics"],
                  ["alert.received", "API (webhooks)", "Flink correlator"],
                  ["alert.correlated", "Flink", "PG writer"],
                  ["responder.joined", "API", "SSE fanout, Flink metrics"],
                  ["responder.left", "API", "SSE fanout"],
                  ["statuspage.published", "API", "CDN invalidation (stretch)"],
                  ["deploy.detected", "API (GitHub)", "Flink correlation"],
                ].map(([topic, producer, consumer]) => (
                  <tr key={topic} style={{ borderBottom: "1px solid var(--border)" }}>
                    <td style={{ padding: "10px 12px", fontFamily: "var(--font-mono)", color: "var(--accent)", fontSize: "0.78rem" }}>{topic}</td>
                    <td style={{ padding: "10px 12px", color: "var(--text-secondary)" }}>{producer}</td>
                    <td style={{ padding: "10px 12px", color: "var(--text-muted)" }}>{consumer}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>

        {/* Quick links */}
        <section style={{ marginTop: 48 }}>
          <h2 style={{ fontSize: "1rem", marginBottom: 16 }}>Quick Links</h2>
          <div className="grid-3">
            {[
              { label: "Kafka UI", url: "http://localhost:8080", icon: "📬" },
              { label: "Flink UI", url: "http://localhost:8081", icon: "⚡" },
              { label: "API Health", url: `${apiUrl}/health`, icon: "💚" },
              { label: "API Stats", url: `${apiUrl}/api/v1/stats`, icon: "📊" },
              { label: "Incidents", url: `${apiUrl}/api/v1/incidents`, icon: "🚨" },
              { label: "Docs", url: "/docs/architecture", icon: "📄" },
            ].map((link) => (
              <a
                key={link.label}
                href={link.url}
                target="_blank"
                rel="noopener noreferrer"
                id={`link-${link.label.toLowerCase().replace(/\s/g, "-")}`}
              >
                <div className="card" style={{ padding: 16, cursor: "pointer" }}>
                  <div style={{ fontSize: "1.4rem", marginBottom: 6 }}>{link.icon}</div>
                  <div style={{ fontSize: "0.875rem", fontWeight: 500 }}>{link.label}</div>
                  <div style={{ fontSize: "0.72rem", color: "var(--text-muted)", marginTop: 2, fontFamily: "var(--font-mono)" }}>
                    {link.url.replace("http://", "").replace("https://", "").split("/")[0]}
                  </div>
                </div>
              </a>
            ))}
          </div>
        </section>
      </div>
    </div>
  );
}
