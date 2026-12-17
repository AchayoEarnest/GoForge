"use client";
import Link from "next/link";
import { Status } from "@/components/ui";
import { useApi } from "@/lib/use-api";

interface Course { slug: string; language: string; title: string; summary: string; lessons: number; completed: number }

export default function Page() {
  const { data, error } = useApi<Course[]>("/courses");
  if (!data) return <Status error={error} />;
  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-bold">Learning academy</h1>
      <ul className="grid gap-4 sm:grid-cols-2">
        {data.map((c) => (
          <li key={c.slug}><Link href={`/learn/${c.slug}`} className="card block h-full space-y-2 hover:border-accent">
            <span className="block text-lg font-semibold">{c.title}</span>
            <span className="block text-sm text-muted">{c.summary}</span>
            <progress className="w-full" max={c.lessons} value={c.completed} aria-label={`${c.title} progress`} />
            <span className="block text-sm text-muted">{c.completed} of {c.lessons} lessons completed</span>
          </Link></li>
        ))}
      </ul>
    </div>
  );
}
