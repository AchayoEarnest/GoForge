export function Status({ error }: { error?: string }) {
  return error
    ? <p role="alert" className="card text-bad">{error}</p>
    : <p role="status" className="text-muted">Loading…</p>;
}

export const verdictText = (v: string) => v.replaceAll("_", " ");
