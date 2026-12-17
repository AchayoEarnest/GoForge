"use client";
import Link from "next/link";
import { Status } from "@/components/ui";
import { useApi } from "@/lib/use-api";

export default function Page() {
  const { data, error } = useApi<{ number: string; title: string; issuedAt: string }[]>("/certificates");
  if (!data) return <Status error={error} />;
  return (
    <div className="mx-auto max-w-2xl space-y-3">
      <h1 className="text-2xl font-bold">Certificates</h1>
      {data.length === 0 && <p className="text-muted">Complete every lesson of a course to earn one.</p>}
      {data.map((c) => <Link key={c.number} href={`/certificates/${c.number}`} className="card block hover:border-accent">
        <span className="font-semibold">{c.title}</span><span className="block text-sm text-muted">{c.number} · {new Date(c.issuedAt).toLocaleDateString()}</span></Link>)}
    </div>
  );
}
