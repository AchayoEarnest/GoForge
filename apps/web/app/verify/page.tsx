"use client";
import Link from "next/link";
import { useState } from "react";
import { api } from "@/lib/api";

// Verification needs a click, so link scanners cannot consume the token.
export default function Verify() {
  const [state, setState] = useState<"idle" | "done" | string>("idle");
  async function verify() {
    try {
      await api("/auth/verify", { token: new URLSearchParams(window.location.search).get("token") ?? "" });
      setState("done");
    } catch (e) { setState((e as Error).message); }
  }
  return (
    <div className="card mx-auto max-w-md space-y-3">
      <h1 className="text-xl font-bold">Verify your email</h1>
      {state === "done"
        ? <p role="status">Verified. <Link className="text-accent underline" href="/login">Sign in</Link></p>
        : <button className="btn" onClick={verify}>Confirm my address</button>}
      {state !== "idle" && state !== "done" && <p role="alert" className="text-bad">{state}</p>}
    </div>
  );
}
