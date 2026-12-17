"use client";
import Link from "next/link";
import { Status } from "@/components/ui";
import { useApi } from "@/lib/use-api";

export default function Page() {
  const { data, error } = useApi<{ id: number; title: string; startsAt: string; endsAt: string; joined: boolean }[]>("/competitions");
  if (!data) return <Status error={error} />;
  return (
    <div className="mx-auto max-w-2xl space-y-3">
      <h1 className="text-2xl font-bold">Competitions</h1>
      {data.length === 0 && <p className="text-muted">No competitions have been announced.</p>}
      {data.map((c) => <Link key={c.id} href={`/competitions/${c.id}`} className="card block hover:border-accent">
        <span className="font-semibold">{c.title}</span>{c.joined && <span className="ml-2 text-sm text-ok">✓ Registered</span>}
        <span className="block text-sm text-muted">{new Date(c.startsAt).toLocaleString()} – {new Date(c.endsAt).toLocaleString()}</span></Link>)}
    </div>
  );
}
