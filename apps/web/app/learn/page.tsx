"use client";
import Link from "next/link";
import { Status } from "@/components/ui";
import { useApi } from "@/lib/use-api";

interface Course { slug: string; language: string; level: string; title: string; summary: string; lessons: number; completed: number }


const LEVELS = ["beginner", "intermediate", "advanced"];
const COLORS: Record<string, string> = { go: "#00add8", python: "#3776ab", javascript: "#e0a800", typescript: "#3178c6" };
const NAMES: Record<string, string> = { go: "Go", python: "Python", javascript: "JavaScript", typescript: "TypeScript" };
const INTRO: Record<string, string> = {
  beginner: "New to programming? Start here. No experience needed.",
  intermediate: "You know the basics. Practise strings, sorting, number puzzles and recursion.",
  advanced: "Ready for a challenge? Binary search, dynamic programming and backtracking.",
};

export default function Page() {
  const { data, error } = useApi<Course[]>("/courses");
  if (!data) return <Status error={error} />;
  return (
    <div className="space-y-10">
      <header className="space-y-2">
        <h1 className="page-title">Learn</h1>
        <p className="lead">Short lessons with code you can run, a quick quiz and a challenge to try. Pick a language and go at your own pace.</p>
      </header>
      {LEVELS.filter((lv) => data.some((c) => c.level === lv)).map((lv) => (
        <section key={lv} className="space-y-4" aria-labelledby={`lv-${lv}`}>
          <div>
            <h2 id={`lv-${lv}`} className="text-xl font-bold capitalize">{lv}</h2>
            <p className="text-sm text-muted">{INTRO[lv]}</p>
          </div>
          <ul className="grid gap-4 [grid-template-columns:repeat(auto-fit,minmax(min(100%,300px),1fr))]">
            {data.filter((c) => c.level === lv).map((c) => {
              const done = c.completed >= c.lessons;
              const started = c.completed > 0;
              return (
                <li key={c.slug}>
                  <Link href={`/learn/${c.slug}`} className="card flex h-full flex-col gap-3 transition hover:border-accent">
                    <span className="chip self-start"><span aria-hidden="true" className="h-2.5 w-2.5 rounded-full" style={{ background: COLORS[c.language] ?? "var(--accent)" }} />{NAMES[c.language] ?? c.language}</span>
                    <span className="block text-lg font-bold">{c.title}</span>
                    <span className="block flex-1 text-sm text-muted">{c.summary}</span>
                    <progress className="w-full" max={c.lessons} value={c.completed} aria-label={`${c.title} progress`} />
                    <span className="flex items-center justify-between text-sm">
                      <span className="text-muted">{c.completed} of {c.lessons} lessons</span>
                      <span className={`font-semibold ${done ? "text-ok" : "text-accent"}`}>{done ? "Completed" : started ? "Continue" : "Start"}</span>
                    </span>
                  </Link>
                </li>
              );
            })}
          </ul>
        </section>
      ))}
    </div>
  );
}
