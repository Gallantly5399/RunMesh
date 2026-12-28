import { FormEvent, useEffect, useState } from "react";
import { listRuns, Resource, Run, submitRun } from "./api";

function newRequestKey(): string {
  if (typeof crypto !== "undefined" && typeof crypto.randomUUID === "function") {
    return crypto.randomUUID();
  }
  return `req-${Date.now()}-${Math.random().toString(16).slice(2, 8)}`;
}

function formatTime(iso: string): string {
  const d = new Date(iso);
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleTimeString();
}

export function App() {
  const [runs, setRuns] = useState<Run[]>([]);
  const [selectedID, setSelectedID] = useState<string>("");
  const [online, setOnline] = useState<boolean>(false);
  const [pollError, setPollError] = useState<string>("");

  // Submission form state.
  const [experiment, setExperiment] = useState("CHECK-001");
  const [title, setTitle] = useState("Local smoke test");
  const [resource, setResource] = useState<Resource>("cpu");
  const [sourceDir, setSourceDir] = useState("/tmp/runmesh-demo");
  const [entry, setEntry] = useState("task.py");
  const [requestKey, setRequestKey] = useState<string>(newRequestKey);
  const [submitting, setSubmitting] = useState(false);
  const [formNotice, setFormNotice] = useState<{ kind: "ok" | "err"; text: string } | null>(null);

  async function refresh() {
    try {
      const next = await listRuns();
      setRuns(next);
      setOnline(true);
      setPollError("");
      setSelectedID((prev) => {
        if (prev && next.some((r) => r.id === prev)) {
          return prev;
        }
        return next[0]?.id ?? "";
      });
    } catch (err) {
      setOnline(false);
      setPollError(err instanceof Error ? err.message : "Unable to reach Go backend");
    }
  }

  useEffect(() => {
    void refresh();
    const timer = window.setInterval(() => {
      void refresh();
    }, 2000);
    return () => window.clearInterval(timer);
  }, []);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setSubmitting(true);
    setFormNotice(null);
    try {
      const id = await submitRun({
        requestKey: requestKey.trim(),
        experiment: experiment.trim(),
        title: title.trim(),
        resource,
        sourceDir: sourceDir.trim(),
        options: { entry: entry.trim() || undefined },
      });
      setSelectedID(id);
      setRequestKey(newRequestKey());
      setFormNotice({ kind: "ok", text: `Submitted run ${id}` });
      await refresh();
    } catch (err) {
      setFormNotice({
        kind: "err",
        text: err instanceof Error ? err.message : "Submission failed",
      });
    } finally {
      setSubmitting(false);
    }
  }

  const selectedRun = runs.find((r) => r.id === selectedID) ?? null;

  return (
    <div className="page">
      <header className="topbar">
        <div className="brand">
          <h1>RunMesh</h1>
          <span className="subtitle">Compute Orchestration Console</span>
        </div>
        <div className="status-bar">
          <span className={`dot ${online ? "dot-ok" : "dot-err"}`} />
          <span>{online ? "API Connected" : "API Offline"}</span>
          <button type="button" className="btn-secondary" onClick={() => void refresh()}>
            Refresh
          </button>
        </div>
      </header>

      {pollError && <div className="banner banner-err">Connection error: {pollError}</div>}

      <main className="layout">
        <section className="card">
          <h2>New Run</h2>
          <form onSubmit={(e) => void handleSubmit(e)} className="form">
            <label>
              Experiment ID
              <input value={experiment} onChange={(e) => setExperiment(e.target.value)} required />
            </label>
            <label>
              Title
              <input value={title} onChange={(e) => setTitle(e.target.value)} required />
            </label>
            <label>
              Resource
              <select value={resource} onChange={(e) => setResource(e.target.value as Resource)}>
                <option value="cpu">CPU</option>
                <option value="gpu">GPU</option>
              </select>
            </label>
            <label>
              Source Directory (absolute path)
              <input value={sourceDir} onChange={(e) => setSourceDir(e.target.value)} required />
            </label>
            <label>
              Entry Script
              <input value={entry} onChange={(e) => setEntry(e.target.value)} placeholder="task.py" />
            </label>
            <label>
              Request Key (idempotency)
              <div className="inline-row">
                <input value={requestKey} onChange={(e) => setRequestKey(e.target.value)} required />
                <button type="button" className="btn-secondary" onClick={() => setRequestKey(newRequestKey())}>
                  New
                </button>
              </div>
            </label>

            {formNotice && (
              <div className={`banner ${formNotice.kind === "ok" ? "banner-ok" : "banner-err"}`}>
                {formNotice.text}
              </div>
            )}

            <button type="submit" className="btn-primary" disabled={submitting}>
              {submitting ? "Submitting..." : "Submit Run"}
            </button>
          </form>
        </section>

        <section className="stack">
          <div className="card">
            <div className="section-head">
              <h2>Runs ({runs.length})</h2>
              <span className="muted">Auto-refreshing every 2s</span>
            </div>
            {runs.length === 0 ? (
              <p className="muted">No runs yet. Submit a local script on the left to test the pipeline.</p>
            ) : (
              <div className="run-list">
                {runs.map((r) => (
                  <button
                    key={r.id}
                    type="button"
                    className={`run-row ${r.id === selectedID ? "run-row-active" : ""}`}
                    onClick={() => setSelectedID(r.id)}
                  >
                    <div className="run-main">
                      <div>
                        <strong>{r.experiment}</strong> · {r.title}
                      </div>
                      <div className="run-meta muted small">
                        <span className="mono">{r.id}</span>
                        <span>platform: {r.platform}</span>
                        <span>resource: {(r.resource ?? "cpu").toUpperCase()}</span>
                      </div>
                    </div>
                    <span className={`badge badge-${r.state}`}>{r.state}</span>
                  </button>
                ))}
              </div>
            )}
          </div>

          <div className="card">
            <h2>Run Details</h2>
            {!selectedRun ? (
              <p className="muted">Select a run to inspect its events and captured logs.</p>
            ) : (
              <div className="details">
                <div className="meta-grid">
                  <div>
                    <span className="muted small">Run ID</span>
                    <div className="mono">{selectedRun.id}</div>
                  </div>
                  <div>
                    <span className="muted small">Platform</span>
                    <div>{selectedRun.platform}</div>
                  </div>
                  <div>
                    <span className="muted small">Execution State</span>
                    <div>
                      <span className={`badge badge-${selectedRun.state}`}>{selectedRun.state}</span>
                    </div>
                  </div>
                  <div>
                    <span className="muted small">Result State</span>
                    <div>{selectedRun.result}</div>
                  </div>
                </div>

                <h3>Events</h3>
                <ul className="event-list">
                  {selectedRun.events.map((ev, idx) => (
                    <li key={`${ev.at}-${idx}`}>
                      <span className="mono muted small">{formatTime(ev.at)}</span>
                      <span>{ev.message}</span>
                    </li>
                  ))}
                </ul>

                <h3>Captured Logs</h3>
                {selectedRun.logs.length === 0 ? (
                  <p className="muted small">No output lines captured yet.</p>
                ) : (
                  <pre className="log-box">{selectedRun.logs.join("\n")}</pre>
                )}
              </div>
            )}
          </div>
        </section>
      </main>
    </div>
  );
}
