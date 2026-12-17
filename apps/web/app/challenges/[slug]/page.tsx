"use client";
import { useParams } from "next/navigation";
import { Discussion } from "@/components/discussion";
import { Status } from "@/components/ui";
import { Workspace } from "@/components/workspace";
import { useApi } from "@/lib/use-api";

interface Challenge {
  title: string; difficulty: string; category: string; xp: number;
  body: { statement: string; inputSpec: string; outputSpec: string; hints: string[]; starters: Record<string, string> };
  examples: { input: string; expected: string }[];
}

export default function Page() {
  const { slug } = useParams<{ slug: string }>();
  const { data: c, error } = useApi<Challenge>(`/challenges/${encodeURIComponent(slug)}`);
  if (!c) return <Status error={error} />;
  return (
    <div className="grid gap-6 lg:grid-cols-[2fr_3fr]">
      <article className="space-y-4">
        <h1 className="text-2xl font-bold">{c.title}</h1>
        <p className="text-sm text-muted">{c.difficulty} · {c.category} · {c.xp} XP</p>
        <p>{c.body.statement}</p>
        <div><h2 className="font-semibold">Input</h2><p className="text-sm">{c.body.inputSpec}</p></div>
        <div><h2 className="font-semibold">Output</h2><p className="text-sm">{c.body.outputSpec}</p></div>
        {c.examples.map((e, i) => <div key={i} className="card text-sm">
          <p className="text-muted">Example {i + 1} input</p><pre className="overflow-x-auto">{e.input}</pre>
          <p className="mt-2 text-muted">Output</p><pre className="overflow-x-auto">{e.expected}</pre></div>)}
        {c.body.hints.map((h, i) => <details key={i} className="text-sm"><summary>Hint {i + 1}</summary><p className="pl-4 text-muted">{h}</p></details>)}
        <Discussion slug={slug} />
      </article>
      <Workspace storageKey={slug} challenge={slug} starters={c.body.starters} />
    </div>
  );
}
