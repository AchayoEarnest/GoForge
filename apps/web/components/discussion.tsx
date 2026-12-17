"use client";
import { useCallback, useEffect, useState } from "react";
import { api } from "@/lib/api";

interface Comment { id: number; body: string; author: string; createdAt: string }

export function Discussion({ slug }: { slug: string }) {
  const path = `/challenges/${encodeURIComponent(slug)}/comments`;
  const [open, setOpen] = useState(false);
  const [comments, setComments] = useState<Comment[]>();
  const [message, setMessage] = useState("");
  const load = useCallback(() => api<Comment[]>(path).then((c) => { setComments(c); setMessage(""); }, (e: Error) => setMessage(e.message)), [path]);
  useEffect(() => { if (open) void load(); }, [open, load]);

  async function post(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    try { await api(path, { body: new FormData(form).get("body") }); form.reset(); await load(); }
    catch (err) { setMessage((err as Error).message); }
  }
  return (
    <details className="card" onToggle={(e) => setOpen(e.currentTarget.open)}>
      <summary className="font-semibold">Discussion</summary>
      <div className="mt-3 space-y-3 text-sm">
        {message && <p role="status" className="text-muted">{message}</p>}
        {comments?.map((c) => <div key={c.id} className="border-t border-line pt-2">
          <p className="whitespace-pre-wrap">{c.body}</p>
          <p className="text-muted">{c.author} · {new Date(c.createdAt).toLocaleDateString()}{" "}
            <button className="underline" onClick={() => api(`/comments/${c.id}/report`, {}).then(() => setMessage("Reported to moderators."), (e: Error) => setMessage(e.message))}>Report</button></p>
        </div>)}
        {comments && <form onSubmit={post} className="space-y-2">
          <label className="block">Add a comment<textarea name="body" required maxLength={2000} rows={3} className="field mt-1" /></label>
          <button className="btn">Post</button></form>}
      </div>
    </details>
  );
}
