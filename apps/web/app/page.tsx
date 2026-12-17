import Link from "next/link";

const features = [
  ["Real execution", "Your code is compiled and run in an isolated container. Errors come from the actual compiler or interpreter."],
  ["Automated grading", "Submissions are tested on the server, including hidden tests."],
  ["Four languages", "Go, Python, JavaScript and TypeScript in one editor."],
  ["Progress that counts", "Earn XP, levels, streaks and achievements by solving problems."],
];

export default function Home() {
  return (
    <div className="space-y-12 py-8">
      <section className="max-w-2xl space-y-5">
        <p className="font-mono text-sm text-accent">Learn. Code. Debug. Build. Compete.</p>
        <h1 className="text-4xl font-bold tracking-tight sm:text-5xl">Learn to program by running real code.</h1>
        <p className="text-lg text-muted">Write a program in your browser, see exactly what it does and get it graded.</p>
        <div className="flex gap-3">
          <Link href="/register" className="btn">Create a free account</Link>
          <Link href="/login" className="btn-ghost">Sign in</Link>
        </div>
      </section>
      <section className="grid gap-4 sm:grid-cols-2">
        {features.map(([t, d]) => <div key={t} className="card"><h2 className="font-semibold">{t}</h2><p className="mt-1 text-sm text-muted">{d}</p></div>)}
      </section>
    </div>
  );
}
