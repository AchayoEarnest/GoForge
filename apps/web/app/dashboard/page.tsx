"use client";
import Link from "next/link";
import { Status, verdictText } from "@/components/ui";
import { useApi } from "@/lib/use-api";

interface Dashboard {
  xp: number; level: number; levelName: string; nextLevelXp: number; solved: number; totalChallenges: number;
  attempts: number; accepted: number; currentStreak: number; longestStreak: number;
  courses: { slug: string; title: string; lessons: number; completed: number }[];
  recent: { id: number; slug: string; title: string; language: string; verdict: string }[];
  languageXp: { language: string; xp: number }[];
  achievements: { id: string; name: string; description: string; earned: boolean }[];
  next: { slug: string; title: string; difficulty: string; category: string }[];
}

export default function Page() {
  const { data: d, error } = useApi<Dashboard>("/student/dashboard");
  const { data: me } = useApi<{ name: string }>("/auth/me");
  if (!d) return <Status error={error} />;
  const stats = [
    ["Level", `${d.level} · ${d.levelName}`], ["XP", d.nextLevelXp ? `${d.xp} / ${d.nextLevelXp}` : d.xp],
    ["Solved", `${d.solved} of ${d.totalChallenges}`], ["Success rate", d.attempts ? `${Math.round((100 * d.accepted) / d.attempts)}%` : "—"],
    ["Current streak", `${d.currentStreak} day(s)`], ["Longest streak", `${d.longestStreak} day(s)`],
  ];
  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center gap-3">
        <h1 className="mr-auto text-2xl font-bold">Welcome{me ? `, ${me.name}` : ""}</h1>
        <Link className="btn" href="/learn">{d.courses.length ? "Continue learning" : "Start learning"}</Link>
        <Link className="btn-ghost" href="/challenges">Practise challenges</Link>
        <Link className="btn-ghost" href="/playground">Start coding</Link>
      </div>
      <dl className="grid grid-cols-2 gap-4 lg:grid-cols-6">
        {stats.map(([k, v]) => <div key={k} className="card"><dt className="text-xs text-muted">{k}</dt><dd className="mt-1 font-semibold">{v}</dd></div>)}
      </dl>
      {d.courses.length > 0 && (
        <section className="card">
          <h2 className="font-semibold">Your courses</h2>
          <ul className="mt-2 space-y-1 text-sm">
            {d.courses.map((c) => <li key={c.slug}><Link className="text-accent underline" href={`/learn/${c.slug}`}>{c.title}</Link>
              <span className="text-muted"> — {c.completed} of {c.lessons} lessons</span></li>)}
          </ul>
        </section>
      )}
      {d.next[0] && (
        <section className="card">
          <h2 className="font-semibold">Recommended next</h2>
          <p className="mt-1 text-sm"><Link className="text-accent underline" href={`/challenges/${d.next[0].slug}`}>{d.next[0].title}</Link>
            <span className="text-muted"> — the next unsolved challenge in order of difficulty ({d.next[0].difficulty}, {d.next[0].category}).</span></p>
        </section>
      )}
      <div className="grid gap-6 lg:grid-cols-2">
        <section className="card">
          <h2 className="font-semibold">Recent submissions</h2>
          {d.recent.length === 0 && <p className="mt-2 text-sm text-muted">Nothing yet. Solve your first challenge.</p>}
          <ul className="mt-2 divide-y divide-line text-sm">
            {d.recent.map((r) => <li key={r.id} className="flex justify-between gap-3 py-2">
              <Link href={`/challenges/${r.slug}`}>{r.title} <span className="text-muted">({r.language})</span></Link>
              <span className={r.verdict === "accepted" ? "text-ok" : "text-bad"}>{verdictText(r.verdict)}</span></li>)}
          </ul>
          {d.languageXp.length > 0 && <p className="mt-3 text-sm text-muted">XP by language: {d.languageXp.map((l) => `${l.language} ${l.xp}`).join(" · ")}</p>}
        </section>
        <section className="card">
          <h2 className="font-semibold">Achievements</h2>
          <ul className="mt-2 grid gap-2 sm:grid-cols-2">
            {d.achievements.map((a) => <li key={a.id} className={`rounded-lg border p-3 text-sm ${a.earned ? "border-accent" : "border-line text-muted"}`}>
              <strong>{a.earned ? "★ " : "☆ "}{a.name}</strong><br />{a.description}<span className="sr-only">{a.earned ? " Earned." : " Not yet earned."}</span></li>)}
          </ul>
        </section>
      </div>
    </div>
  );
}
