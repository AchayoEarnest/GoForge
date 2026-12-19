"use client";
import Link from "next/link";
import { useParams } from "next/navigation";
import { Discussion } from "@/components/discussion";
import { Icon } from "@/components/icons";
import { DifficultyBadge, Status } from "@/components/ui";
import { Workspace } from "@/components/workspace";
import { useApi } from "@/lib/use-api";

interface Challenge {
  title: string; difficulty: string; category: string; xp: number;
  body: { statement: string; inputSpec: string; outputSpec: string; hints: string[]; starters: Record<string, string> };
  examples: { input: string; expected: string }[];
}

function Block({ label, children }: { label: string; children: React.ReactNode }) {
  return <div className="space-y-1"><h2 className="text-sm font-bold text-muted">{label}</h2><div>{children}</div></div>;
}

export default function Page() {
  const { slug } = useParams<{ slug: string }>();
  const { data: c, error } = useApi<Challenge>(`/challenges/${encodeURIComponent(slug)}`);
  if (!c) return <Status error={error} />;
  return (
    <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,2fr)_minmax(0,3fr)]">
      <article className="min-w-0 space-y-5">
        <Link className="text-sm text-accent" href="/challenges">← All challenges</Link>
        <header className="space-y-3">
          <h1 className="page-title">{c.title}</h1>
          <p className="flex flex-wrap items-center gap-2 text-sm text-muted">
            <DifficultyBadge level={c.difficulty} />
            <span className="chip">{c.category}</span>
            <span className="chip text-amber"><Icon name="bolt" size={13} />{c.xp} XP</span>
          </p>
        </header>

        <section className="card space-y-4">
          <p className="text-base leading-relaxed">{c.body.statement}</p>
          <Block label="Input"><p className="text-sm">{c.body.inputSpec}</p></Block>
          <Block label="Output"><p className="text-sm">{c.body.outputSpec}</p></Block>
        </section>

        {c.examples.map((e, i) => (
          <section key={i} className="card space-y-3" aria-label={`Example ${i + 1}`}>
            <h2 className="font-bold">Example {i + 1}</h2>
            <div className="grid gap-3 sm:grid-cols-2">
              <div className="min-w-0"><p className="mb-1 text-xs font-semibold text-muted">Input</p><pre className="overflow-x-auto rounded-lg bg-surface-2 p-3 font-mono text-sm">{e.input}</pre></div>
              <div className="min-w-0"><p className="mb-1 text-xs font-semibold text-muted">Output</p><pre className="overflow-x-auto rounded-lg bg-surface-2 p-3 font-mono text-sm">{e.expected}</pre></div>
            </div>
          </section>
        ))}

        {c.body.hints.length > 0 && (
          <section className="space-y-2" aria-label="Hints">
            {c.body.hints.map((h, i) => (
              <details key={i} className="card group !p-0">
                <summary className="cursor-pointer list-none rounded-2xl px-5 py-3 text-sm font-semibold marker:hidden hover:text-accent">Stuck? Show hint {i + 1}</summary>
                <p className="border-t border-line px-5 py-3 text-sm text-muted">{h}</p>
              </details>
            ))}
          </section>
        )}
        <Discussion slug={slug} />
      </article>
      <div className="min-w-0"><Workspace storageKey={slug} challenge={slug} starters={c.body.starters} /></div>
    </div>
  );
}
