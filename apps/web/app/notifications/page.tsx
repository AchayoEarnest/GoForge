"use client";
import Link from "next/link";
import { Status } from "@/components/ui";
import { useAction } from "@/lib/act";
import { useApi } from "@/lib/use-api";

export default function Page() {
  const { data, error } = useApi<{ id: number; message: string; link: string; read: boolean; createdAt: string }[]>("/notifications");
  const { act } = useAction();
  if (!data) return <Status error={error} />;
  return (
    <div className="mx-auto max-w-2xl space-y-3">
      <div className="flex justify-between"><h1 className="text-2xl font-bold">Notifications</h1>
        <button className="btn-ghost" onClick={() => act("/notifications/read")}>Mark all read</button></div>
      {data.length === 0 && <p className="text-muted">Nothing yet.</p>}
      {data.map((n) => <Link key={n.id} href={n.link} className={`card block hover:border-accent ${n.read ? "text-muted" : "font-semibold"}`}>
        {n.message}{!n.read && <span className="sr-only"> (unread)</span>}<span className="block text-xs font-normal text-muted">{new Date(n.createdAt).toLocaleString()}</span></Link>)}
    </div>
  );
}
