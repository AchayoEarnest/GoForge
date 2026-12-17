"use client";
import Link from "next/link";
import { Status } from "@/components/ui";
import { useAction } from "@/lib/act";
import { useApi } from "@/lib/use-api";

interface Data {
  organizations: { id: number; name: string; role: string; staffCode: string | null }[];
  classes: { id: number; name: string; organization: string; manage: boolean }[];
}

export default function Page() {
  const { data, error } = useApi<Data>("/organizations");
  const { act, error: failed } = useAction();
  if (!data) return <Status error={error} />;
  const field = (e: React.FormEvent<HTMLFormElement>, name: string) => { e.preventDefault(); return String(new FormData(e.currentTarget).get(name)); };
  const input = (name: string, label: string) => <label className="text-sm">{label}<input name={name} required maxLength={100} className="field mt-1" /></label>;
  return (
    <div className="space-y-5">
      <h1 className="text-2xl font-bold">Classes and institutions</h1>
      {failed && <p role="alert" className="text-bad">{failed}</p>}
      <form className="card flex flex-wrap items-end gap-3" onSubmit={(e) => act("/join", { code: field(e, "code") })}>
        {input("code", "Join with a class or instructor code")}<button className="btn">Join</button>
        <p className="w-full text-sm text-muted">Instructors of a class you join can see your progress and your attempts at challenges they assign.</p>
      </form>
      <section className="space-y-2">
        <h2 className="font-semibold">Your classes</h2>
        {data.classes.length === 0 && <p className="text-sm text-muted">You are not in a class yet.</p>}
        <ul className="grid gap-3 sm:grid-cols-2">
          {data.classes.map((c) => <li key={c.id}><Link href={`/classes/${c.id}`} className="card block hover:border-accent">
            <span className="font-semibold">{c.name}</span><span className="block text-sm text-muted">{c.organization}{c.manage && " · you manage this class"}</span></Link></li>)}
        </ul>
      </section>
      {data.organizations.filter((o) => o.role !== "student").map((o) => (
        <section key={o.id} className="card space-y-3">
          <h2 className="font-semibold">{o.name} <span className="text-sm font-normal text-muted">({o.role})</span></h2>
          {o.staffCode && <p className="text-sm">Instructor code: <code className="font-mono">{o.staffCode}</code> <span className="text-muted">Share it only with teaching staff.</span></p>}
          <form className="flex flex-wrap items-end gap-3" onSubmit={(e) => act(`/organizations/${o.id}/classes`, { name: field(e, "name") })}>
            {input("name", "New class name")}<button className="btn">Create class</button></form>
        </section>
      ))}
      <details className="card"><summary className="font-semibold">Register an institution</summary>
        <form className="mt-3 flex flex-wrap items-end gap-3" onSubmit={(e) => act("/organizations", { name: field(e, "name") })}>
          {input("name", "Institution name")}<button className="btn">Register</button></form>
      </details>
    </div>
  );
}
