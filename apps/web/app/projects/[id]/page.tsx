"use client";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useCallback, useEffect, useRef, useState } from "react";
import { Status } from "@/components/ui";
import { Workspace } from "@/components/workspace";
import { api, type SourceFile } from "@/lib/api";
import { useApi } from "@/lib/use-api";

interface Project { name: string; language: string; files: SourceFile[] }

export default function Page() {
  const { id } = useParams<{ id: string }>();
  const { data, error } = useApi<Project>(`/projects/${encodeURIComponent(id)}`);
  if (!data) return <Status error={error} />;
  return <Editor key={id} id={id} project={data} />;
}

function Editor({ id, project }: { id: string; project: Project }) {
  const [state, setState] = useState("Saved");
  const [versions, setVersions] = useState<{ id: number; createdAt: string }[]>();
  const [initial, setInitial] = useState({ files: project.files, revision: 0 });
  const latest = useRef(project.files);
  const lastSaved = useRef(JSON.stringify(project.files));
  const timer = useRef<ReturnType<typeof setTimeout>>(undefined);
  const chain = useRef(Promise.resolve());

  // Saves run one after another, so an older request cannot overwrite a newer one.
  const save = useCallback(() => {
    clearTimeout(timer.current);
    chain.current = chain.current.then(async () => {
      const files = latest.current, snapshot = JSON.stringify(files);
      if (snapshot === lastSaved.current) return;
      setState("Saving…");
      try {
        await api(`/projects/${id}`, { name: project.name, language: project.language, files });
        lastSaved.current = snapshot;
        setState("Saved");
      } catch (e) { setState(`Not saved: ${(e as Error).message}`); }
    });
  }, [id, project]);
  const onChange = useCallback((files: SourceFile[]) => {
    latest.current = files;
    if (JSON.stringify(files) === lastSaved.current) return;
    setState("Unsaved changes");
    clearTimeout(timer.current);
    timer.current = setTimeout(save, 1200);
  }, [save]);
  useEffect(() => {
    const warn = (e: BeforeUnloadEvent) => { if (JSON.stringify(latest.current) !== lastSaved.current) e.preventDefault(); };
    window.addEventListener("beforeunload", warn);
    return () => { window.removeEventListener("beforeunload", warn); save(); };
  }, [save]);

  async function restore(version: number) {
    const v = await api<{ files: SourceFile[] }>(`/projects/${id}/versions/${version}`);
    if (!window.confirm("Replace the current files with this version?")) return;
    setInitial((i) => ({ files: v.files, revision: i.revision + 1 }));
    setVersions(undefined);
  }
  return (
    <div className="space-y-3">
      <div className="flex flex-wrap items-center gap-3">
        <Link className="text-sm text-accent" href="/projects">← Projects</Link>
        <h1 className="mr-auto text-2xl font-bold">{project.name}</h1>
        <span role="status" className="text-sm text-muted">{state}</span>
        <button className="btn-ghost" onClick={save}>Save</button>
        <button className="btn-ghost" onClick={() => api<typeof versions>(`/projects/${id}/versions`).then(setVersions)}>History</button>
      </div>
      {versions && <ul className="card flex flex-wrap gap-2 text-sm">
        {versions.length === 0 && <li className="text-muted">No earlier versions yet.</li>}
        {versions.map((v) => <li key={v.id}><button className="btn-ghost" onClick={() => restore(v.id)}>{new Date(v.createdAt).toLocaleString()}</button></li>)}
      </ul>}
      <Workspace key={initial.revision} storageKey={`project:${id}`} only={project.language} saved={{ files: initial.files, onChange }} />
    </div>
  );
}
