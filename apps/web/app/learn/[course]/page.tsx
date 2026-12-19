"use client";
import Link from "next/link";
import { useParams } from "next/navigation";
import { Status } from "@/components/ui";
import { useApi } from "@/lib/use-api";

interface Course { title: string; summary: string; level: string; lessons: { slug: string; module: string; title: string; completed: boolean }[] }

export default function Page() {
  const { course } = useParams<{ course: string }>();
  const { data, error } = useApi<Course>(`/courses/${encodeURIComponent(course)}`);
  if (!data) return <Status error={error} />;
  const next = data.lessons.find((l) => !l.completed);
  const done = data.lessons.filter((l) => l.completed).length;
  const number = new Map(data.lessons.map((l, i) => [l.slug, i + 1]));
  return (
    <div className="mx-auto max-w-4xl space-y-6">
      <Link className="text-sm text-accent" href="/learn">← All courses</Link>
      <header className="space-y-3">
        <p className="chip">{data.level.charAt(0).toUpperCase() + data.level.slice(1)} level</p>
        <h1 className="page-title">{data.title}</h1>
        <p className="lead">{data.summary}</p>
        <div className="flex flex-wrap items-center gap-4">
          {next
            ? <Link className="btn px-5 py-3" href={`/learn/${course}/${next.slug}`}>{next === data.lessons[0] ? "Start course" : "Continue learning"}</Link>
            : <p className="font-semibold text-ok">✓ Course completed. Well done!</p>}
          <div className="min-w-48 flex-1 space-y-1 sm:max-w-xs">
            <progress className="w-full" max={data.lessons.length} value={done} aria-label="Course progress" />
            <p className="text-sm text-muted">{done} of {data.lessons.length} lessons done</p>
          </div>
        </div>
      </header>
      {[...new Set(data.lessons.map((l) => l.module))].map((m) => (
        <section key={m} className="card">
          <h2 className="font-bold">{m}</h2>
          <ul className="mt-2 divide-y divide-line">
            {data.lessons.filter((l) => l.module === m).map((l) => (
              <li key={l.slug}>
                <Link className="flex items-center gap-3 py-3 transition hover:text-accent" href={`/learn/${course}/${l.slug}`}>
                  <span aria-hidden="true" className={`grid h-7 w-7 shrink-0 place-items-center rounded-full text-xs font-bold ${l.completed ? "bg-ok text-white" : "bg-surface-2 text-muted"}`}>{l.completed ? "✓" : number.get(l.slug)}</span>
                  <span className="flex-1">{l.title}</span>
                  {l.completed && <span className="text-sm text-ok">Done</span>}
                </Link>
              </li>
            ))}
          </ul>
        </section>
      ))}
    </div>
  );
}
