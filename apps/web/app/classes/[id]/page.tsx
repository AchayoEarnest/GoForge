"use client";
import Link from "next/link";
import { useParams } from "next/navigation";
import { Status, verdictText } from "@/components/ui";
import { useAction } from "@/lib/act";
import { useApi } from "@/lib/use-api";

interface Data {
  name: string; manage: boolean; joinCode?: string;
  assignments: { id: number; title: string; dueAt: string; slug: string; challenge: string; solved: boolean }[];
  leaderboard: { name: string; xp: number }[];
  students?: { id: number; name: string; email: string; lessons: number; solved: number }[];
  submissions?: { id: number; name: string; challenge: string; language: string; verdict: string; late: boolean }[];
}

export default function Page() {
  const { id } = useParams<{ id: string }>();
  const path = `/classes/${encodeURIComponent(id)}`;
  const { data: d, error } = useApi<Data>(path);
  const { data: challenges } = useApi<{ slug: string; title: string }[]>("/challenges");
  const { act, error: failed } = useAction();
  if (!d) return <Status error={error} />;

  function assign(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    void act(`${path}/assignments`, { title: f.get("title"), dueAt: new Date(String(f.get("due"))).toISOString(), challenges: f.getAll("challenge") });
  }
  return (
    <div className="space-y-5">
      <h1 className="text-2xl font-bold">{d.name}</h1>
      {d.joinCode && <p>Student join code: <code className="font-mono">{d.joinCode}</code></p>}
      {failed && <p role="alert" className="text-bad">{failed}</p>}
      <section className="card">
        <h2 className="font-semibold">Assignments</h2>
        {d.assignments.length === 0 && <p className="mt-2 text-sm text-muted">Nothing assigned yet.</p>}
        <ul className="mt-2 divide-y divide-line text-sm">
          {d.assignments.map((a) => <li key={`${a.id}-${a.slug}`} className="flex flex-wrap justify-between gap-2 py-2">
            <span>{a.title}: <Link className="text-accent underline" href={`/challenges/${a.slug}`}>{a.challenge}</Link></span>
            <span className="text-muted">due {new Date(a.dueAt).toLocaleString()}{!d.manage && (a.solved ? " · ✓ solved" : " · not solved")}</span></li>)}
        </ul>
      </section>
      {d.manage && challenges && (
        <details className="card"><summary className="font-semibold">Set an assignment</summary>
          <form onSubmit={assign} className="mt-3 space-y-3">
            <label className="block text-sm">Title<input name="title" required maxLength={100} className="field mt-1" /></label>
            <label className="block text-sm">Due<input name="due" type="datetime-local" required className="field mt-1" /></label>
            <fieldset className="grid gap-1 text-sm sm:grid-cols-3"><legend>Challenges</legend>
              {challenges.map((c) => <label key={c.slug} className="flex gap-2"><input type="checkbox" name="challenge" value={c.slug} />{c.title}</label>)}</fieldset>
            <button className="btn">Assign</button>
          </form>
        </details>
      )}
      {d.students && (
        <section className="card overflow-x-auto">
          <h2 className="font-semibold">Students</h2>
          <table className="mt-2 w-full text-left text-sm"><thead className="text-muted"><tr><th>Name</th><th>Email</th><th>Lessons</th><th>Solved</th><th><span className="sr-only">Actions</span></th></tr></thead>
            <tbody>{d.students.map((s) => <tr key={s.id} className="border-t border-line"><td className="py-2">{s.name}</td><td>{s.email}</td><td>{s.lessons}</td><td>{s.solved}</td>
              <td><button className="btn-ghost" onClick={() => { if (window.confirm(`Remove ${s.name}?`)) void act(`${path}/remove`, { userId: s.id }); }}>Remove</button></td></tr>)}</tbody></table>
        </section>
      )}
      {d.submissions && (
        <section className="card">
          <h2 className="font-semibold">Submissions to review</h2>
          <ul className="mt-2 divide-y divide-line text-sm">
            {d.submissions.map((s) => <li key={s.id} className="py-2"><Link className="text-accent underline" href={`/submissions/${s.id}`}>{s.name}: {s.challenge}</Link>
              <span className="text-muted"> ({s.language}) {verdictText(s.verdict)}{s.late && " · late"}</span></li>)}
          </ul>
        </section>
      )}
      <section className="card">
        <h2 className="font-semibold">Class leaderboard</h2>
        <ol className="mt-2 list-decimal pl-5 text-sm">{d.leaderboard.map((r, i) => <li key={i}>{r.name} — {r.xp} XP</li>)}</ol>
      </section>
    </div>
  );
}
