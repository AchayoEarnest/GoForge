"use client";
import Link from "next/link";
import { useState } from "react";
import { api } from "@/lib/api";

export default function Page() {
  const [done, setDone] = useState(false);
  const [error, setError] = useState("");
  async function submit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const password = new FormData(e.currentTarget).get("password");
    try { await api("/auth/reset-password", { token: new URLSearchParams(window.location.search).get("token") ?? "", password }); setDone(true); }
    catch (err) { setError((err as Error).message); }
  }
  return (
    <div className="card mx-auto max-w-md space-y-3">
      <h1 className="text-xl font-bold">Choose a new password</h1>
      {done ? <p role="status">Password changed. <Link className="text-accent underline" href="/login">Sign in</Link></p> : (
        <form onSubmit={submit} className="space-y-3">
          <label className="block text-sm">New password (10+ characters)<input name="password" type="password" minLength={10} required autoComplete="new-password" className="field mt-1" /></label>
          <button className="btn">Save password</button>
        </form>)}
      {error && <p role="alert" className="text-bad">{error}</p>}
    </div>
  );
}
