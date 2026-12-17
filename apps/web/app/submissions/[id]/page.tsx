"use client";
import { useParams } from "next/navigation";
import { Status, verdictText } from "@/components/ui";
import { useAction } from "@/lib/act";
import type { SourceFile } from "@/lib/api";
import { useApi } from "@/lib/use-api";

interface Data {
  submission: { challenge: string; language: string; verdict: string; passed: number; total: number; files: string };
  feedback: { comment: string; author: string; createdAt: string }[];
  canComment: boolean;
}

export default function Page() {
  const { id } = useParams<{ id: string }>();
  const path = `/submissions/${encodeURIComponent(id)}`;
  const { data: d, error } = useApi<Data>(path);
  const { act, error: failed } = useAction();
  if (!d) return <Status error={error} />;
  const s = d.submission;
  return (
    <div className="mx-auto max-w-3xl space-y-4">
      <h1 className="text-2xl font-bold">{s.challenge}</h1>
      <p className="text-muted">{s.language} · {verdictText(s.verdict)} · {s.passed}/{s.total} tests</p>
      {(JSON.parse(s.files) as SourceFile[]).map((f) => <section key={f.name} className="card"><h2 className="font-mono text-sm text-muted">{f.name}</h2><pre className="mt-2 overflow-x-auto text-sm">{f.content}</pre></section>)}
      <section className="card space-y-2">
        <h2 className="font-semibold">Feedback</h2>
        {d.feedback.length === 0 && <p className="text-sm text-muted">No feedback yet.</p>}
        {d.feedback.map((f, i) => <div key={i} className="border-t border-line pt-2 text-sm"><p className="whitespace-pre-wrap">{f.comment}</p><p className="text-muted">{f.author}</p></div>)}
        {d.canComment && <form className="space-y-2" onSubmit={(e) => { e.preventDefault(); void act(`${path}/feedback`, { comment: new FormData(e.currentTarget).get("comment") }); }}>
          <label className="block text-sm">Comment<textarea name="comment" required maxLength={2000} rows={3} className="field mt-1" /></label>
          <button className="btn">Send feedback</button></form>}
        {failed && <p role="alert" className="text-bad">{failed}</p>}
      </section>
    </div>
  );
}
