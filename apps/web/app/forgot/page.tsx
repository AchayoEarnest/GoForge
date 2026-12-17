"use client";
import { useState } from "react";
import { api } from "@/lib/api";

export default function Page() {
  const [done, setDone] = useState<{ message: string; devLink?: string }>();
  const [error, setError] = useState("");
  async function submit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    try { setDone(await api("/auth/forgot-password", { email: new FormData(e.currentTarget).get("email") })); }
    catch (err) { setError((err as Error).message); }
  }
  return (
    <div className="card mx-auto max-w-md space-y-3">
      <h1 className="text-xl font-bold">Reset your password</h1>
      {done ? <p role="status">{done.message} {done.devLink && <a className="text-accent underline" href={done.devLink}>Development link</a>}</p> : (
        <form onSubmit={submit} className="space-y-3">
          <label className="block text-sm">Email<input name="email" type="email" required className="field mt-1" /></label>
          <button className="btn">Send reset link</button>
        </form>)}
      {error && <p role="alert" className="text-bad">{error}</p>}
    </div>
  );
}
