import Link from "next/link";

const languages = [["Go", "#00add8"], ["Python", "#3776ab"], ["JavaScript", "#e0a800"], ["TypeScript", "#3178c6"]];

const steps = [
  ["Read a short lesson", "Each lesson explains one idea in plain words and gives you code you can change and run."],
  ["Check yourself", "A quick quiz tells you what stuck. Wrong answers do not cost you anything, so try again."],
  ["Solve a challenge", "Write your own solution. It is run and graded on the server, including tests you cannot see."],
  ["Watch your progress grow", "Earn XP, keep a streak and collect certificates as you finish courses."],
];

export default function Home() {
  return (
    <div className="space-y-16 lg:space-y-24">
      <section className="grid items-center gap-10 lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)] lg:gap-16">
        <div className="space-y-6">
          <h1 className="text-4xl font-extrabold sm:text-5xl xl:text-6xl">Learn to code by writing real programs.</h1>
          <p className="lead">Pick a language, write code in your browser and see exactly what it does. Short lessons, instant feedback, nothing to install.</p>
          <div className="flex flex-wrap gap-3">
            <Link href="/register" className="btn px-5 py-3 text-base">Create a free account</Link>
            <Link href="/login" className="btn-ghost px-5 py-3 text-base">Sign in</Link>
          </div>
          <ul className="flex flex-wrap gap-2" aria-label="Languages you can learn">
            {languages.map(([name, color]) => (
              <li key={name} className="chip text-sm"><span aria-hidden="true" className="h-2.5 w-2.5 rounded-full" style={{ background: color }} />{name}</li>
            ))}
          </ul>
        </div>

        <figure className="min-w-0">
          <div className="overflow-hidden rounded-2xl border border-line bg-surface" style={{ boxShadow: "var(--shadow)" }}>
            <div className="flex items-center justify-between border-b border-line bg-surface-2 px-4 py-2 font-mono text-sm">
              <span>squares.py</span>
              <span className="chip">Example</span>
            </div>
            <pre className="overflow-x-auto p-5 font-mono text-sm leading-7 sm:text-base" aria-label="Example Python program"><code>
              <span className="text-accent">for</span> i <span className="text-accent">in</span> range(1, 4):{"\n"}
              {"    "}print(i * i)
            </code></pre>
            <div className="border-t border-line bg-surface-2 px-5 py-4 font-mono text-sm">
              <p className="mb-1 font-sans text-xs font-semibold text-muted">Output</p>
              <pre aria-label="Program output">1{"\n"}4{"\n"}9</pre>
            </div>
          </div>
          <figcaption className="mt-3 text-sm text-muted">Every lesson has an editor like this. Change the code, press Run and see what happens.</figcaption>
        </figure>
      </section>

      <section className="space-y-6" aria-labelledby="how">
        <h2 id="how" className="text-2xl font-extrabold sm:text-3xl">How learning works here</h2>
        <ol className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          {steps.map(([title, text], i) => (
            <li key={title} className="card space-y-2">
              <span aria-hidden="true" className="grid h-8 w-8 place-items-center rounded-full bg-surface-2 text-sm font-bold text-accent">{i + 1}</span>
              <h3 className="font-semibold">{title}</h3>
              <p className="text-sm text-muted">{text}</p>
            </li>
          ))}
        </ol>
      </section>

      <section className="card flex flex-wrap items-center justify-between gap-4 p-6 sm:p-8">
        <div className="space-y-1">
          <h2 className="text-xl font-extrabold sm:text-2xl">Ready to write your first program?</h2>
          <p className="text-muted">It takes under a minute to start. The first lesson is five minutes long.</p>
        </div>
        <Link href="/register" className="btn px-5 py-3 text-base">Start learning</Link>
      </section>
    </div>
  );
}
