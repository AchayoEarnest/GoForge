"use client";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useState } from "react";
import { Status } from "@/components/ui";
import { Workspace } from "@/components/workspace";
import { api } from "@/lib/api";
import { useApi } from "@/lib/use-api";

interface Lesson {
  title: string; language: string; completed: boolean;
  body: { text: string; example: string; output: string; challenge: string; more?: string[] };
  quiz: { prompt: string; options: string[] }[];
}
interface Result { passed: boolean; xpAwarded: number; results: { correct: boolean; explanation?: string }[] }
interface Course { lessons: { slug: string; title: string }[] }

// Renders `inline code` without interpreting any other markup.
const rich = (text: string) => text.split("`").map((part, i) =>
  i % 2 ? <code key={i} className="rounded bg-surface px-1 font-mono text-sm">{part}</code> : part);

export default function Page() {
  const { course, lesson } = useParams<{ course: string; lesson: string }>();
  return <LessonView key={`${course}/${lesson}`} course={course} lesson={lesson} />;
}

function LessonView({ course, lesson }: { course: string; lesson: string }) {
  const base = `/courses/${encodeURIComponent(course)}`;
  const { data: l, error } = useApi<Lesson>(`${base}/lessons/${encodeURIComponent(lesson)}`);
  const { data: outline } = useApi<Course>(base);
  if (!l) return <Status error={error} />;
  const at = outline?.lessons.findIndex((x) => x.slug === lesson) ?? -1;
  const next = at >= 0 ? outline?.lessons[at + 1] : undefined;
  return (
    <div className="grid gap-6 lg:grid-cols-2">
      <article className="min-w-0 space-y-4">
        <Link className="text-sm text-accent" href={`/learn/${course}`}>← Course outline</Link>
        <h1 className="text-2xl font-bold">{l.title}{l.completed && <span className="ml-2 text-sm text-ok">✓ Done</span>}</h1>
        {l.body.text.split("\n\n").map((p, i) => <p key={i}>{rich(p)}</p>)}
        <div className="card text-sm"><p className="text-muted">The example prints</p><pre className="overflow-x-auto">{l.body.output}</pre></div>
        <Quiz url={`${base}/lessons/${encodeURIComponent(lesson)}/quiz`} questions={l.quiz} />
        {!!l.body.more?.length && (
          <p className="text-sm text-muted">More practice:{" "}
            {l.body.more.map((s, i) => <span key={s}>{i > 0 && ", "}<Link className="text-accent" href={`/challenges/${s}`}>{s.replace(/-/g, " ")}</Link></span>)}
          </p>
        )}
        <div className="flex flex-wrap gap-2">
          {l.body.challenge && <Link className="btn-ghost" href={`/challenges/${l.body.challenge}`}>Practise: related challenge</Link>}
          {next && <Link className="btn-ghost" href={`/learn/${course}/${next.slug}`}>Next lesson: {next.title} →</Link>}
        </div>
      </article>
      <section aria-label="Try the example" className="min-w-0">
        <Workspace storageKey={`lesson:${course}/${lesson}`} only={l.language} starters={{ [l.language]: l.body.example }} />
      </section>
    </div>
  );
}

function Quiz({ url, questions }: { url: string; questions: Lesson["quiz"] }) {
  const [answers, setAnswers] = useState<(number | undefined)[]>([]);
  const [result, setResult] = useState<Result>();
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true); setError("");
    try { setResult(await api<Result>(url, { answers })); }
    catch (err) { setError((err as Error).message); }
    finally { setBusy(false); }
  }

  const complete = questions.every((_, i) => answers[i] !== undefined);
  return (
    <form onSubmit={submit} className="card space-y-4">
      <h2 className="font-semibold">Check your understanding</h2>
      {questions.map((q, i) => (
        <fieldset key={i} className="space-y-1 text-sm">
          <legend className="font-medium">{i + 1}. {q.prompt}</legend>
          {q.options.map((o, j) => <label key={j} className="flex gap-2">
            <input type="radio" name={`q${i}`} checked={answers[i] === j}
              onChange={() => { const a = [...answers]; a[i] = j; setAnswers(a); setResult(undefined); }} />{o}</label>)}
          {result && <p className={result.results[i].correct ? "text-ok" : "text-bad"}>
            {result.results[i].correct ? `✓ ${result.results[i].explanation}` : "✗ Not quite. Read the lesson again and retry."}</p>}
        </fieldset>
      ))}
      {error && <p role="alert" className="text-sm text-bad">{error}</p>}
      <p role="status" className="text-sm text-ok">{result?.passed && `Lesson complete${result.xpAwarded ? `, +${result.xpAwarded} XP` : ""}.`}</p>
      <button className="btn" disabled={!complete || busy}>{busy ? "Checking…" : "Check answers"}</button>
    </form>
  );
}
