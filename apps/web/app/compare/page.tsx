"use client";
import { useState } from "react";

const languages = ["Go", "Python", "JavaScript", "TypeScript"];
const topics: Record<string, { note: string; code: string[] }> = {
  "Sum a list": {
    note: "Go spells out the loop. Python has a built-in. JavaScript folds with reduce, and TypeScript adds checked types to the same code.",
    code: ["func sum(a []int) (t int) {\n\tfor _, x := range a {\n\t\tt += x\n\t}\n\treturn\n}", "def total(a):\n    return sum(a)",
      "const sum = (a) =>\n  a.reduce((t, x) => t + x, 0);", "const sum = (a: number[]): number =>\n  a.reduce((t, x) => t + x, 0);"],
  },
  "Error handling": {
    note: "Go returns errors as values that the caller checks. The other three throw exceptions that unwind until caught.",
    code: ["n, err := strconv.Atoi(s)\nif err != nil {\n\tfmt.Println(\"not a number\")\n}", "try:\n    n = int(s)\nexcept ValueError:\n    print('not a number')",
      "const n = Number(s);\nif (Number.isNaN(n)) {\n  throw new Error('not a number');\n}", "function parse(s: string): number {\n  const n = Number(s);\n  if (Number.isNaN(n)) throw new Error('not a number');\n  return n;\n}"],
  },
  "Concurrency": {
    note: "Goroutines can run in parallel on several cores. Python's asyncio and JavaScript promises interleave waiting tasks on one thread.",
    code: ["var wg sync.WaitGroup\nfor _, u := range urls {\n\twg.Add(1)\n\tgo func() {\n\t\tdefer wg.Done()\n\t\tfetch(u)\n\t}()\n}\nwg.Wait()",
      "await asyncio.gather(\n    *(fetch(u) for u in urls))", "await Promise.all(urls.map(fetch));", "const pages: Response[] =\n  await Promise.all(urls.map((u) => fetch(u)));"],
  },
};

export default function Page() {
  const [topic, setTopic] = useState("Sum a list");
  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-bold">Compare languages</h1>
      <div className="flex flex-wrap gap-2">
        {Object.keys(topics).map((t) => <button key={t} aria-pressed={t === topic} className={t === topic ? "btn" : "btn-ghost"} onClick={() => setTopic(t)}>{t}</button>)}
      </div>
      <p className="text-muted">{topics[topic].note}</p>
      <div className="grid gap-3 md:grid-cols-2">
        {languages.map((l, i) => <section key={l} className="card"><h2 className="mb-2 font-semibold">{l}</h2><pre className="overflow-x-auto text-sm">{topics[topic].code[i]}</pre></section>)}
      </div>
    </div>
  );
}
