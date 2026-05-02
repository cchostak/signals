"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import Link from "next/link";

const API = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8088";

export default function NewIncidentPage() {
  const router = useRouter();
  const [form, setForm] = useState({
    title: "",
    service_name: "",
    severity: "high" as "critical" | "high" | "medium" | "low",
  });
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  function handleChange(e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) {
    setForm((f) => ({ ...f, [e.target.name]: e.target.value }));
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!form.title || !form.service_name) return;
    setSubmitting(true);
    setError(null);
    try {
      const res = await fetch(`${API}/api/v1/incidents`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(form),
      });
      if (!res.ok) {
        const data = await res.json();
        setError(data.error ?? "Failed to create incident");
        return;
      }
      const inc = await res.json();
      router.push(`/incidents/${inc.id}`);
    } catch {
      setError("Could not reach the API. Is the server running?");
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <div style={{ minHeight: "100vh", display: "flex", alignItems: "center", justifyContent: "center", padding: 24 }}>
      <div style={{ width: "100%", maxWidth: 520 }}>
        <Link href="/" style={{ fontSize: "0.85rem", color: "var(--text-muted)", display: "block", marginBottom: 24 }}>
          ← Back to dashboard
        </Link>

        <div className="card card--elevated" style={{ padding: 36 }}>
          <div style={{ marginBottom: 28 }}>
            <h1 style={{ fontSize: "1.4rem", marginBottom: 6 }}>🚨 Declare Incident</h1>
            <p style={{ fontSize: "0.875rem", color: "var(--text-muted)" }}>
              Create a new incident room. Team members will be notified.
            </p>
          </div>

          {error && (
            <div className="badge badge--critical" style={{ display: "block", padding: "10px 14px", marginBottom: 20, borderRadius: "var(--radius-md)", fontSize: "0.85rem" }}>
              ⚠️ {error}
            </div>
          )}

          <form onSubmit={handleSubmit} style={{ display: "flex", flexDirection: "column", gap: 20 }}>
            <div className="form-group">
              <label htmlFor="title" className="form-label">Incident title *</label>
              <input
                id="title"
                name="title"
                className="input"
                placeholder="e.g. Elevated 5xx errors on checkout-api"
                value={form.title}
                onChange={handleChange}
                required
                autoFocus
              />
            </div>

            <div className="form-group">
              <label htmlFor="service_name" className="form-label">Affected service *</label>
              <input
                id="service_name"
                name="service_name"
                className="input"
                placeholder="e.g. checkout-api"
                value={form.service_name}
                onChange={handleChange}
                required
              />
            </div>

            <div className="form-group">
              <label htmlFor="severity" className="form-label">Severity</label>
              <select
                id="severity"
                name="severity"
                className="select"
                value={form.severity}
                onChange={handleChange}
              >
                <option value="critical">🔴 Critical — Service down, major impact</option>
                <option value="high">🟠 High — Significant degradation</option>
                <option value="medium">🟡 Medium — Partial impact</option>
                <option value="low">🟢 Low — Minor or cosmetic</option>
              </select>
            </div>

            {/* Severity preview */}
            <div className={`badge badge--${form.severity}`} style={{ width: "fit-content", padding: "6px 14px" }}>
              {form.severity.charAt(0).toUpperCase() + form.severity.slice(1)} incident will be created
            </div>

            <button
              id="btn-create-incident"
              type="submit"
              className="btn btn--primary"
              disabled={submitting || !form.title || !form.service_name}
              style={{ padding: "12px", fontSize: "0.95rem", marginTop: 8 }}
            >
              {submitting ? "Creating..." : "Create Incident Room →"}
            </button>
          </form>
        </div>
      </div>
    </div>
  );
}
