export class ApiError extends Error {
  constructor(public status: number, message: string) { super(message); }
}

export async function api<T>(path: string, body?: unknown): Promise<T> {
  const res = await fetch(`/api/v1${path}`, body === undefined ? undefined : {
    method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body),
  });
  const data: unknown = await res.json().catch(() => null);
  if (!res.ok) {
    const message = (data as { error?: { message?: string } } | null)?.error?.message;
    throw new ApiError(res.status, message ?? "The server could not be reached.");
  }
  return data as T;
}

export interface Language { id: string; name: string; version: string; extension: string; entryFile: string; starter: string; canFormat: boolean }
export interface SourceFile { name: string; content: string }
export interface Diagnostic { category: string; file?: string; line?: number; column?: number; message: string; explanation: string }
export interface TestResult { index: number; hidden: boolean; verdict: string; timeMs: number; input?: string; expected?: string; actual?: string }
export interface Outcome {
  verdict: string; stdout: string; stderr: string; exitCode: number; timeMs: number; diagnostics: Diagnostic[];
  tests?: TestResult[]; passed: number; total: number; formatted?: string;
}
export interface Execution { status: "queued" | "running" | "completed" | "failed" | "timed_out" | "cancelled"; result: Outcome | null }
