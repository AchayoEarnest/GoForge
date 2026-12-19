"use client";
import Link from "next/link";
import { Icon } from "@/components/icons";
import { DifficultyBadge, Empty, Stat, Status, VerdictPill } from "@/components/ui";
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

const days = (n: number) => `${n} ${n === 1 ? "day" : "days"}`;

export default function Page() {
  const { data: d, error } = useApi<Dashboard>("/student/dashboard");
  const { data: me } = useApi<{ name: string }>("/auth/me");
  if (!d) return <Status error={error} />;
  const first = me?.name?.split(" ")[0];
  const rate = d.attempts ? `${Math.round((100 * d.accepted) / d.attempts)}%` : "—";
  const earned = d.achievements.filter((a) => a.earned).length;

  return (
    <div className="space-y-6">
      <header className="flex flex-wrap items-end gap-4">
        <div className="mr-auto space-y-1">
          <h1 className="page-title">{first ? `Hi, ${first}` : "Welcome back"}</h1>
          <p className="text-muted">{d.solved === 0 ? "Ready for your first challenge? Pick a lesson to warm up." : `You have solved ${d.solved} of ${d.totalChallenges} challenges. Keep going!`}</p>
        </div>
        <div className="flex flex-wrap gap-2">
          <Link className="btn" href="/learn">{d.courses.length ? "Continue learning" : "Start learning"}</Link>
          <Link className="btn-ghost" href="/challenges">Challenges</Link>
          <Link className="btn-ghost" href="/playground">Playground</Link>
        </div>
      </header>

      <section className="grid gap-4 lg:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]" aria-label="Your level and streak">
        <div className="card flex flex-wrap items-center gap-5">
          <div aria-hidden="true" className="grid h-20 w-20 shrink-0 place-items-center rounded-2xl bg-accent text-3xl font-extrabold text-on-accent">{d.level}</div>
          <div className="min-w-48 flex-1 space-y-2">
            <div>
              <p className="text-sm text-muted">Level {d.level}</p>
              <p className="text-xl font-extrabold">{d.levelName}</p>
            </div>
            {d.nextLevelXp > 0 ? (
              <>
                <progress className="w-full" max={d.nextLevelXp} value={Math.min(d.xp, d.nextLevelXp)} aria-label="Progress to the next level" />
                <p className="text-sm text-muted">{d.xp} XP · {Math.max(d.nextLevelXp - d.xp, 0)} XP to level {d.level + 1}</p>
              </>
            ) : <p className="text-sm text-muted">{d.xp} XP · top level reached</p>}
          </div>
        </div>
        <div className="card flex items-center gap-4">
          <span className="grid h-14 w-14 shrink-0 place-items-center rounded-2xl bg-[color-mix(in_srgb,var(--amber)_16%,transparent)] text-amber"><Icon name="flame" size={30} /></span>
          <div>
            <p className="text-3xl font-extrabold leading-none">{days(d.currentStreak)}</p>
            <p className="mt-1 text-sm text-muted">{d.currentStreak ? "Current streak. Solve or learn today to keep it." : "Start a streak by learning something today."}</p>
            <p className="text-xs text-muted">Longest: {days(d.longestStreak)}</p>
          </div>
        </div>
      </section>

      <dl className="grid grid-cols-2 gap-3 sm:gap-4 xl:grid-cols-4">
        <Stat icon="check" tint="ok" label="Challenges solved" value={`${d.solved}/${d.totalChallenges}`} />
        <Stat icon="target" tint="accent" label="Success rate" value={rate} hint={d.attempts ? `${d.accepted} of ${d.attempts} attempts` : "No attempts yet"} />
        <Stat icon="bolt" tint="amber" label="Total XP" value={d.xp} />
        <Stat icon="trophy" tint="violet" label="Achievements" value={`${earned}/${d.achievements.length}`} />
      </dl>

      <div className="grid gap-6 lg:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
        <section className="card space-y-4" aria-labelledby="courses-h">
          <div className="flex items-center justify-between"><h2 id="courses-h" className="text-lg font-bold">Your courses</h2><Link className="text-sm text-accent" href="/learn">All courses</Link></div>
          {d.courses.length === 0
            ? <Empty title="No course started yet"><Link className="text-accent" href="/learn">Pick a language and open your first lesson.</Link></Empty>
            : <ul className="grid gap-3 [grid-template-columns:repeat(auto-fit,minmax(min(100%,260px),1fr))]">
                {d.courses.map((c) => (
                  <li key={c.slug}>
                    <Link href={`/learn/${c.slug}`} className="block h-full space-y-2 rounded-xl border border-line p-4 transition hover:border-accent">
                      <span className="block font-semibold">{c.title}</span>
                      <progress className="w-full" max={c.lessons} value={c.completed} aria-label={`${c.title} progress`} />
                      <span className="block text-sm text-muted">{c.completed} of {c.lessons} lessons</span>
                    </Link>
                  </li>
                ))}
              </ul>}
        </section>

        <div className="space-y-6">
          {d.next[0] && (
            <section className="card space-y-3" aria-labelledby="next-h">
              <h2 id="next-h" className="text-lg font-bold">Try this next</h2>
              <div className="space-y-1">
                <p className="font-semibold">{d.next[0].title}</p>
                <p className="flex flex-wrap items-center gap-2 text-sm text-muted"><DifficultyBadge level={d.next[0].difficulty} />{d.next[0].category}</p>
              </div>
              <Link className="btn w-full" href={`/challenges/${d.next[0].slug}`}>Open challenge <Icon name="arrow" size={16} /></Link>
            </section>
          )}
          {d.languageXp.length > 0 && (
            <section className="card space-y-2" aria-labelledby="lang-h">
              <h2 id="lang-h" className="text-lg font-bold">XP by language</h2>
              <ul className="flex flex-wrap gap-2">{d.languageXp.map((l) => <li key={l.language} className="chip capitalize">{l.language} · {l.xp} XP</li>)}</ul>
            </section>
          )}
        </div>
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <section className="card space-y-3" aria-labelledby="recent-h">
          <h2 id="recent-h" className="text-lg font-bold">Recent submissions</h2>
          {d.recent.length === 0
            ? <Empty title="Nothing submitted yet"><Link className="text-accent" href="/challenges">Solve your first challenge.</Link></Empty>
            : <ul className="divide-y divide-line">
                {d.recent.map((r) => (
                  <li key={r.id} className="flex items-center justify-between gap-3 py-2.5">
                    <Link className="min-w-0 hover:text-accent" href={`/challenges/${r.slug}`}><span className="font-medium">{r.title}</span> <span className="text-sm capitalize text-muted">{r.language}</span></Link>
                    <VerdictPill verdict={r.verdict} />
                  </li>
                ))}
              </ul>}
        </section>

        <section className="card space-y-3" aria-labelledby="ach-h">
          <h2 id="ach-h" className="text-lg font-bold">Achievements</h2>
          <ul className="grid gap-3 sm:grid-cols-2">
            {d.achievements.map((a) => (
              <li key={a.id} className={`flex gap-3 rounded-xl border p-3 ${a.earned ? "border-accent bg-[color-mix(in_srgb,var(--accent)_8%,transparent)]" : "border-line opacity-70"}`}>
                <span className={`grid h-9 w-9 shrink-0 place-items-center rounded-full ${a.earned ? "bg-accent text-on-accent" : "bg-surface-2 text-muted"}`}><Icon name={a.earned ? "trophy" : "lock"} size={18} /></span>
                <span className="min-w-0 text-sm"><strong className="block">{a.name}</strong><span className="text-muted">{a.description}</span><span className="sr-only">{a.earned ? " Earned." : " Not yet earned."}</span></span>
              </li>
            ))}
          </ul>
        </section>
      </div>
    </div>
  );
}
