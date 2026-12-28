export type Resource = "cpu" | "gpu";

export type RunState =
  | "queued"
  | "submitting"
  | "remote_queued"
  | "unconfirmed"
  | "running"
  | "succeeded"
  | "failed"
  | "cancelled"
  | "unknown";

export type ResultState =
  | "pending"
  | "collecting"
  | "ready"
  | "unavailable"
  | "failed";

export interface RunEvent {
  at: string;
  message: string;
}

export interface Run {
  id: string;
  experiment: string;
  title: string;
  researchId: string;
  platform: string;
  resource?: Resource;
  timing?: boolean;
  state: RunState;
  result: ResultState;
  events: RunEvent[];
  logs: string[];
}

export interface SubmitSpec {
  requestKey: string;
  experiment: string;
  title: string;
  researchId?: string;
  resource: Resource;
  sourceDir: string;
  options: {
    entry?: string;
  };
}

async function parseError(res: Response): Promise<string> {
  try {
    const body = (await res.json()) as { message?: string };
    if (body.message) {
      return body.message;
    }
  } catch {
    // Ignore non-JSON error bodies and fall back to HTTP status text.
  }
  return `HTTP ${res.status} ${res.statusText}`;
}

export async function listRuns(): Promise<Run[]> {
  const res = await fetch("/api/runs", { cache: "no-store" });
  if (!res.ok) {
    throw new Error(await parseError(res));
  }
  const data = (await res.json()) as { runs: Run[] };
  return data.runs ?? [];
}

export async function submitRun(spec: SubmitSpec): Promise<string> {
  const res = await fetch("/api/runs", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(spec),
  });
  if (!res.ok) {
    throw new Error(await parseError(res));
  }
  const data = (await res.json()) as { id: string };
  return data.id;
}
