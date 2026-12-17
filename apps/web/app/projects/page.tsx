"use client";
import Link from "next/link";
import { useState } from "react";
import { Status } from "@/components/ui";
import { api, type Language } from "@/lib/api";
import { useApi } from "@/lib/use-api";

interface Project { id: number; name: string; language: string; updatedAt: string }

export default function Page() {
  const { data, error } = useApi<Project[]>("/projects");
  const { data: languages } = useApi<Language[]>("/languages");
  const [failed, setFailed] = useState("");
  if (!data || !languages) return <Status error={error} />;

  async function act(fn: () => Promise<unknown>) {
    try { await fn(); window.location.reload(); } catch (e) { setFailed((e as Error).message); }
  }
  async function create(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    const lang = languages!.find((l) => l.id === f.get("language"))!;
    try {
      const { id } = await api<{ id: number }>("/projects", { name: f.get("name"), language: lang.id, files: [{ name: lang.entryFile, content: lang.starter }] });
      window.location.assign(`/projects/${id}`);
    } catch (err) { setFailed((err as Error).message); }
  }
  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-bold">Projects</h1>
      <form onSubmit={create} className="card flex flex-wrap items-end gap-3">
        <label className="text-sm">Name<input name="name" required maxLength={60} className="field mt-1" /></label>
        <label className="text-sm">Language<select name="language" className="field mt-1">{languages.map((l) => <option key={l.id} value={l.id}>{l.name}</option>)}</select></label>
        <button className="btn">Create project</button>
      </form>
      {failed && <p role="alert" className="text-bad">{failed}</p>}
      {data.length === 0 && <p className="text-muted">No projects yet.</p>}
      <ul className="space-y-2">
        {data.map((p) => <li key={p.id} className="card flex flex-wrap items-center gap-3">
          <Link className="mr-auto font-semibold hover:text-accent" href={`/projects/${p.id}`}>{p.name}
            <span className="ml-2 text-sm font-normal text-muted">{p.language} · saved {new Date(p.updatedAt).toLocaleString()}</span></Link>
          <a className="btn-ghost" href={`/api/v1/projects/${p.id}/export`}>Download</a>
          <button className="btn-ghost" onClick={() => act(() => api(`/projects/${p.id}/duplicate`, {}))}>Duplicate</button>
          <button className="btn-ghost" onClick={() => { if (window.confirm(`Delete ${p.name}? This cannot be undone.`)) void act(() => api(`/projects/${p.id}/delete`, {})); }}>Delete</button>
        </li>)}
      </ul>
    </div>
  );
}
