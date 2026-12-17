"use client";
import Link from "next/link";
import { useState } from "react";
import { Status } from "@/components/ui";
import { useApi } from "@/lib/use-api";

interface Item { slug: string; title: string; difficulty: string; category: string; xp: number; solved: boolean }

export default function Page() {
  const { data, error } = useApi<Item[]>("/challenges");
  const [difficulty, setDifficulty] = useState("");
  if (!data) return <Status error={error} />;
  return (
    <div className="space-y-4">
      <div className="flex items-center gap-3">
        <h1 className="mr-auto text-2xl font-bold">Coding challenges</h1>
        <label className="text-sm">Difficulty{" "}
          <select className="field !w-auto" value={difficulty} onChange={(e) => setDifficulty(e.target.value)}>
            <option value="">All</option>
            {[...new Set(data.map((c) => c.difficulty))].map((d) => <option key={d}>{d}</option>)}
          </select>
        </label>
      </div>
      <ul className="grid gap-3 sm:grid-cols-2">
        {data.filter((c) => !difficulty || c.difficulty === difficulty).map((c) => (
          <li key={c.slug}><Link href={`/challenges/${c.slug}`} className="card block hover:border-accent">
            <span className="font-semibold">{c.title}</span>{c.solved && <span className="ml-2 text-sm text-ok">✓ Solved</span>}
            <span className="mt-1 block text-sm text-muted">{c.difficulty} · {c.category} · {c.xp} XP</span>
          </Link></li>
        ))}
      </ul>
    </div>
  );
}
