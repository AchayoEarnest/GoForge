"use client";
import { useState } from "react";
import { Status } from "@/components/ui";
import { useAction } from "@/lib/act";
import { api } from "@/lib/api";
import { useApi } from "@/lib/use-api";

interface Overview {
  counts: Record<string, number>; workers: number;
  hardest: { title: string; attempts: number; passRate: number }[];
  languages: { id: string; name: string; enabled: boolean }[];
  reports: { id: number; body: string; author: string; reports: number }[];
}
const iso = (v: FormDataEntryValue | null) => new Date(String(v)).toISOString();

export default function Page() {
  const { data: d, error } = useApi<Overview>("/admin/overview");
  const { data: challenges } = useApi<{ slug: string; title: string }[]>("/challenges");
  const { act, error: failed } = useAction();
  const [message, setMessage] = useState("");
  if (!d) return <Status error={error} />;

  async function toggle(id: string, enabled: boolean) {
    const res = await fetch(`/api/v1/admin/languages/${id}`, { method: "PATCH", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ enabled }) });
    if (res.ok) window.location.reload(); else setMessage("Could not change the language.");
  }
  async function send(e: React.FormEvent<HTMLFormElement>, path: string, build: (f: FormData) => unknown) {
    e.preventDefault();
    const form = e.currentTarget;
    try { await api(path, build(new FormData(form))); form.reset(); setMessage("Created."); }
    catch (err) { setMessage((err as Error).message); }
  }
  const input = (name: string, label: string, type = "text", required = true) =>
    <label className="block text-sm">{label}<input name={name} type={type} required={required} className="field mt-1" /></label>;
  const area = (name: string, label: string) =>
    <label className="block text-sm">{label}<textarea name={name} required rows={2} className="field mt-1 font-mono" /></label>;
  // Test cases are entered as two public and two hidden input/output pairs.
  const tests = (f: FormData) => [0, 1, 2, 3].filter((i) => f.get(`in${i}`)).map((i) => ({ input: f.get(`in${i}`), expected: f.get(`out${i}`), hidden: i >= 2 }));

  return (
    <div className="space-y-5">
      <h1 className="text-2xl font-bold">Administration</h1>
      {(failed || message) && <p role="status" className="card">{failed || message}</p>}
      <dl className="grid grid-cols-2 gap-3 md:grid-cols-4">
        {Object.entries({ ...d.counts, workersOnline: d.workers }).map(([k, v]) => <div key={k} className="card"><dt className="text-xs text-muted">{k}</dt><dd className="font-semibold">{v}</dd></div>)}
      </dl>
      <section className="card"><h2 className="font-semibold">Languages</h2>
        {d.languages.map((l) => <label key={l.id} className="mr-5 inline-flex gap-2 text-sm"><input type="checkbox" checked={l.enabled} onChange={(e) => toggle(l.id, e.target.checked)} />{l.name}</label>)}</section>
      <section className="card"><h2 className="font-semibold">Hardest challenges</h2>
        <ul className="text-sm">{d.hardest.map((h) => <li key={h.title}>{h.title} — {h.passRate}% of {h.attempts} attempts passed</li>)}</ul></section>
      <section className="card"><h2 className="font-semibold">Reported comments</h2>
        {d.reports.length === 0 && <p className="text-sm text-muted">None.</p>}
        {d.reports.map((r) => <div key={r.id} className="flex justify-between gap-3 border-t border-line py-2 text-sm"><span>{r.author}: {r.body} ({r.reports})</span>
          <button className="btn-ghost" onClick={() => act(`/admin/comments/${r.id}/hide`)}>Hide</button></div>)}</section>
      <details className="card"><summary className="font-semibold">New competition</summary>
        <form className="mt-3 space-y-3" onSubmit={(e) => send(e, "/admin/competitions", (f) => ({ title: f.get("title"), description: f.get("description"), startsAt: iso(f.get("start")), endsAt: iso(f.get("end")), challenges: f.getAll("challenge") }))}>
          {input("title", "Title")}{input("description", "Description", "text", false)}{input("start", "Starts", "datetime-local")}{input("end", "Ends", "datetime-local")}
          <fieldset className="grid gap-1 text-sm sm:grid-cols-3"><legend>Challenges</legend>{challenges?.map((c) => <label key={c.slug} className="flex gap-2"><input type="checkbox" name="challenge" value={c.slug} />{c.title}</label>)}</fieldset>
          <button className="btn">Create competition</button></form></details>
      <details className="card"><summary className="font-semibold">New challenge</summary>
        <form className="mt-3 space-y-3" onSubmit={(e) => send(e, "/admin/challenges", (f) => ({
          slug: f.get("slug"), title: f.get("title"), difficulty: f.get("difficulty"), category: f.get("category"), xp: Number(f.get("xp")), checker: "lines",
          statement: f.get("statement"), inputSpec: f.get("inputSpec"), outputSpec: f.get("outputSpec"), hints: [], releaseAt: f.get("release") ? iso(f.get("release")) : null, tests: tests(f) }))}>
          {input("title", "Title")}{input("slug", "Slug (for example double-it)")}{input("category", "Category")}{input("xp", "XP", "number")}
          <label className="block text-sm">Difficulty<select name="difficulty" className="field mt-1">{["beginner", "easy", "intermediate", "advanced", "expert"].map((x) => <option key={x}>{x}</option>)}</select></label>
          {area("statement", "Problem statement")}{input("inputSpec", "Input format")}{input("outputSpec", "Output format")}
          {input("release", "Release at (empty for now; set it to a competition start to keep it secret)", "datetime-local", false)}
          {[0, 1, 2, 3].map((i) => <div key={i} className="grid gap-2 sm:grid-cols-2">{area(`in${i}`, `${i < 2 ? "Public" : "Hidden"} test ${i + 1} input`)}{area(`out${i}`, "Expected output")}</div>)}
          <p className="text-sm text-muted">After creating it, solve it yourself to check the tests before students see it.</p>
          <button className="btn">Create challenge</button></form></details>
    </div>
  );
}
