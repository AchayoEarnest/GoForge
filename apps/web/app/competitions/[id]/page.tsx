"use client";
import Link from "next/link";
import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import { Status } from "@/components/ui";
import { useAction } from "@/lib/act";
import { api } from "@/lib/api";
import { useApi } from "@/lib/use-api";

interface Data {
  title: string; description: string; startsAt: string; endsAt: string; joined: boolean; state: "upcoming" | "running" | "finished";
  challenges: { slug: string; title: string; xp: number }[];
  standings: { name: string; score: number; penalty: number; solved: number }[];
}

export default function Page() {
  const { id } = useParams<{ id: string }>();
  const path = `/competitions/${encodeURIComponent(id)}`;
  const { data, error } = useApi<Data>(path);
  const { act, error: failed } = useAction();
  const [live, setLive] = useState<Data>();
  // Refresh standings while the competition is running.
  useEffect(() => {
    if (data?.state !== "running") return;
    const t = setInterval(() => void api<Data>(path).then(setLive).catch(() => {}), 10_000);
    return () => clearInterval(t);
  }, [data?.state, path]);
  const d = live ?? data;
  if (!d) return <Status error={error} />;
  return (
    <div className="mx-auto max-w-3xl space-y-4">
      <h1 className="text-2xl font-bold">{d.title}</h1>
      <p className="text-muted">{d.state} · {new Date(d.startsAt).toLocaleString()} – {new Date(d.endsAt).toLocaleString()}</p>
      <p className="whitespace-pre-wrap">{d.description}</p>
      {!d.joined && d.state !== "finished" && <button className="btn" onClick={() => act(`${path}/join`)}>Register</button>}
      {failed && <p role="alert" className="text-bad">{failed}</p>}
      {d.challenges.length > 0 && <ul className="card divide-y divide-line">
        {d.challenges.map((c) => <li key={c.slug} className="py-2"><Link className="text-accent underline" href={`/challenges/${c.slug}`}>{c.title}</Link> <span className="text-sm text-muted">{c.xp} points</span></li>)}</ul>}
      <section className="card overflow-x-auto">
        <h2 className="font-semibold">Standings</h2>
        <p className="text-sm text-muted">Ties go to the lower penalty: minutes to solve plus 10 per wrong attempt. Registered names are shown to all.</p>
        <table className="mt-2 w-full text-left text-sm"><thead className="text-muted"><tr><th>Rank</th><th>Name</th><th>Solved</th><th>Score</th><th>Penalty</th></tr></thead>
          <tbody>{d.standings.map((r, i) => <tr key={i} className="border-t border-line"><td className="py-2">{i + 1}</td><td>{r.name}</td><td>{r.solved}</td><td>{r.score}</td><td>{r.penalty}</td></tr>)}</tbody></table>
      </section>
    </div>
  );
}
