"use client";
import Link from "next/link";
import { useMemo, useState } from "react";
import { Icon } from "@/components/icons";
import { DifficultyBadge, Empty, Status } from "@/components/ui";
import { useApi } from "@/lib/use-api";

interface Item { slug: string; title: string; difficulty: string; category: string; xp: number; solved: boolean }

const ORDER = ["beginner", "easy", "intermediate", "advanced"];

export default function Page() {
  const { data, error } = useApi<Item[]>("/challenges");
  const [difficulty, setDifficulty] = useState("");
  const [status, setStatus] = useState<"all" | "todo" | "solved">("all");
  const [query, setQuery] = useState("");

  const levels = useMemo(() => ORDER.filter((l) => data?.some((c) => c.difficulty === l)), [data]);
  const shown = useMemo(() => [...(data ?? [])].sort((a, b) => ORDER.indexOf(a.difficulty) - ORDER.indexOf(b.difficulty) || a.xp - b.xp || a.title.localeCompare(b.title)).filter((c) =>
    (!difficulty || c.difficulty === difficulty) &&
    (status === "all" || (status === "solved") === c.solved) &&
    (!query || `${c.title} ${c.category}`.toLowerCase().includes(query.toLowerCase()))), [data, difficulty, status, query]);

  if (!data) return <Status error={error} />;
  const solved = data.filter((c) => c.solved).length;
  const pill = (active: boolean) => `rounded-full border px-3.5 py-1.5 text-sm font-medium transition ${active ? "border-accent bg-accent text-on-accent" : "border-line bg-surface text-muted hover:border-accent hover:text-accent"}`;

  return (
    <div className="space-y-6">
      <header className="flex flex-wrap items-end gap-4">
        <div className="mr-auto space-y-1">
          <h1 className="page-title">Challenges</h1>
          <p className="lead">Write a program, run it, then submit it. Your solution is graded on the server against tests you cannot see.</p>
        </div>
        <div className="w-full min-w-56 space-y-1 sm:w-64">
          <progress className="w-full" max={data.length} value={solved} aria-label="Challenges solved" />
          <p className="text-sm text-muted">{solved} of {data.length} solved</p>
        </div>
      </header>

      <div className="flex flex-wrap items-center gap-3">
        <div className="relative w-full sm:w-72">
          <Icon name="search" size={16} className="pointer-events-none absolute left-3.5 top-1/2 -translate-y-1/2 text-muted" />
          <input className="field !pl-10" type="search" placeholder="Search challenges" aria-label="Search challenges" value={query} onChange={(e) => setQuery(e.target.value)} />
        </div>
        <div className="flex flex-wrap gap-2" role="group" aria-label="Filter by difficulty">
          <button type="button" className={pill(!difficulty)} aria-pressed={!difficulty} onClick={() => setDifficulty("")}>All levels</button>
          {levels.map((l) => <button key={l} type="button" className={`${pill(difficulty === l)} capitalize`} aria-pressed={difficulty === l} onClick={() => setDifficulty(difficulty === l ? "" : l)}>{l}</button>)}
        </div>
        <div className="flex flex-wrap gap-2 sm:ml-auto" role="group" aria-label="Filter by progress">
          {([["all", "All"], ["todo", "To do"], ["solved", "Solved"]] as const).map(([k, label]) => <button key={k} type="button" className={pill(status === k)} aria-pressed={status === k} onClick={() => setStatus(k)}>{label}</button>)}
        </div>
      </div>

      {shown.length === 0
        ? <Empty title="No challenges match">Try a different search or clear a filter.</Empty>
        : <ul className="grid gap-4 [grid-template-columns:repeat(auto-fit,minmax(min(100%,280px),1fr))]">
            {shown.map((c) => (
              <li key={c.slug}>
                <Link href={`/challenges/${c.slug}`} className="card flex h-full flex-col gap-3 transition hover:border-accent">
                  <span className="flex items-start justify-between gap-2">
                    <span className="text-lg font-bold leading-snug">{c.title}</span>
                    {c.solved && <span className="grid h-7 w-7 shrink-0 place-items-center rounded-full bg-ok text-white" title="Solved"><Icon name="check" size={16} /><span className="sr-only">Solved</span></span>}
                  </span>
                  <span className="flex flex-wrap items-center gap-2 text-sm text-muted">
                    <DifficultyBadge level={c.difficulty} />
                    <span>{c.category}</span>
                  </span>
                  <span className="mt-auto flex items-center justify-between text-sm">
                    <span className="inline-flex items-center gap-1 font-semibold text-amber"><Icon name="bolt" size={15} />{c.xp} XP</span>
                    <span className="font-semibold text-accent">{c.solved ? "Solve again" : "Start"}</span>
                  </span>
                </Link>
              </li>
            ))}
          </ul>}
    </div>
  );
}
