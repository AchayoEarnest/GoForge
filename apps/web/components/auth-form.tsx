"use client";
import Link from "next/link";
import { useState } from "react";
import { api } from "@/lib/api";

export function AuthForm({ mode }: { mode: "login" | "register" }) {
  const [error, setError] = useState("");
  const [done, setDone] = useState<{ message: string; devLink?: string }>();
  const [busy, setBusy] = useState(false);
  const register = mode === "register";

  async function submit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    setBusy(true); setError("");
    try {
      const body = { email: f.get("email"), password: f.get("password"), ...(register && { name: f.get("name") }) };
      if (register) setDone(await api("/auth/register", body));
      else { await api("/auth/login", body); window.location.assign("/dashboard"); }
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setBusy(false);
    }
  }

  if (done) return (
    <div className="card mx-auto max-w-md space-y-3" role="status">
      <p>{done.message}</p>
      {done.devLink && <p className="text-sm text-muted">Development mode. <a className="text-accent underline" href={done.devLink}>Verify this account</a></p>}
    </div>
  );
  return (
    <form onSubmit={submit} className="card mx-auto max-w-md space-y-4">
      <h1 className="text-2xl font-bold">{register ? "Create your account" : "Sign in"}</h1>
      {register && <label className="block text-sm">Name<input name="name" required maxLength={60} autoComplete="name" className="field mt-1" /></label>}
      <label className="block text-sm">Email<input name="email" type="email" required autoComplete="email" className="field mt-1" /></label>
      <label className="block text-sm">Password
        <input name="password" type="password" required minLength={register ? 10 : 1} autoComplete={register ? "new-password" : "current-password"} className="field mt-1" />
        {register && <span className="text-muted">At least 10 characters.</span>}
      </label>
      {error && <p role="alert" className="text-sm text-bad">{error}</p>}
      {!register && <Link className="block text-sm text-accent" href="/forgot">Forgot your password?</Link>}
      <button className="btn w-full" disabled={busy}>{busy ? "Please wait…" : register ? "Create account" : "Sign in"}</button>
      <p className="text-sm text-muted">{register
        ? <>Already registered? <Link className="text-accent" href="/login">Sign in</Link></>
        : <>New here? <Link className="text-accent" href="/register">Create an account</Link></>}</p>
    </form>
  );
}
