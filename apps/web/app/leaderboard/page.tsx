"use client";
import { useState } from "react";
import { Status } from "@/components/ui";
import { api } from "@/lib/api";
import { useApi } from "@/lib/use-api";

function Privacy() {
  const { data } = useApi<{ showOnLeaderboard: boolean }>("/student/preferences");
  const [error, setError] = useState("");
  if (!data) return null;
  async function change(showOnLeaderboard: boolean) {
    try {
      await api("/student/preferences", { showOnLeaderboard });
      window.location.reload();
    } catch (e) { setError((e as Error).message); }
  }
  return (
    <label className="flex gap-2 text-sm">
      <input type="checkbox" defaultChecked={data.showOnLeaderboard} onChange={(e) => change(e.target.checked)} />
      Show my name on the leaderboard {error && <span role="alert" className="text-bad">{error}</span>}
    </label>
  );
}

export default function Page() {
  const { data, error } = useApi<{ name: string; xp: number; solved: number }[]>("/leaderboard");
  if (!data) return <Status error={error} />;
  return (
    <div className="mx-auto max-w-2xl space-y-4">
      <h1 className="text-2xl font-bold">All-time leaderboard</h1>
      <p className="text-sm text-muted">XP comes from lessons and challenges. Each counts once, so repeats earn nothing.</p>
      <Privacy />
      {data.length === 0 ? <p className="card">No one has scored yet.</p> : (
        <table className="card w-full text-left text-sm">
          <thead><tr className="text-muted"><th className="p-3">Rank</th><th>Name</th><th>Solved</th><th>XP</th></tr></thead>
          <tbody>{data.map((r, i) => <tr key={i} className="border-t border-line"><td className="p-3">{i + 1}</td><td>{r.name}</td><td>{r.solved}</td><td>{r.xp}</td></tr>)}</tbody>
        </table>
      )}
    </div>
  );
}
