"use client";
import Link from "next/link";
import { useParams } from "next/navigation";
import { Status } from "@/components/ui";
import { useApi } from "@/lib/use-api";

interface Course { title: string; summary: string; lessons: { slug: string; module: string; title: string; completed: boolean }[] }

export default function Page() {
  const { course } = useParams<{ course: string }>();
  const { data, error } = useApi<Course>(`/courses/${encodeURIComponent(course)}`);
  if (!data) return <Status error={error} />;
  const next = data.lessons.find((l) => !l.completed);
  return (
    <div className="mx-auto max-w-2xl space-y-5">
      <h1 className="text-2xl font-bold">{data.title}</h1>
      <p className="text-muted">{data.summary}</p>
      {next
        ? <Link className="btn" href={`/learn/${course}/${next.slug}`}>{next === data.lessons[0] ? "Start course" : "Continue learning"}</Link>
        : <p className="text-ok">✓ Course completed</p>}
      {[...new Set(data.lessons.map((l) => l.module))].map((m) => (
        <section key={m} className="card">
          <h2 className="font-semibold">{m}</h2>
          <ul className="mt-2 divide-y divide-line">
            {data.lessons.filter((l) => l.module === m).map((l) => <li key={l.slug} className="flex justify-between py-2">
              <Link className="hover:text-accent" href={`/learn/${course}/${l.slug}`}>{l.title}</Link>
              {l.completed && <span className="text-sm text-ok">✓ Done</span>}</li>)}
          </ul>
        </section>
      ))}
    </div>
  );
}
