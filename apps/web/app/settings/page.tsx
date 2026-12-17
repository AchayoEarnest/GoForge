"use client";
import { useState } from "react";
import { Status } from "@/components/ui";
import { api } from "@/lib/api";
import { useApi } from "@/lib/use-api";

export default function Page() {
  const { data: me, error } = useApi<{ name: string; email: string }>("/auth/me");
  const [message, setMessage] = useState("");
  if (!me) return <Status error={error} />;

  async function submit(e: React.FormEvent<HTMLFormElement>, path: string) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    if (path === "delete" && !window.confirm("Permanently delete your account and all your work?")) return;
    try {
      await api(`/account/${path}`, { current: f.get("current"), ...(path === "password" && { password: f.get("password") }) });
      window.location.assign(path === "delete" ? "/" : "/login");
    } catch (err) { setMessage((err as Error).message); }
  }
  async function download() {
    const data = await api("/account/export");
    const a = document.createElement("a");
    a.href = URL.createObjectURL(new Blob([JSON.stringify(data, null, 2)], { type: "application/json" }));
    a.download = "goforge-data.json";
    a.click();
    URL.revokeObjectURL(a.href);
  }
  const password = (name: string, label: string, auto: string) =>
    <label className="block text-sm">{label}<input name={name} type="password" required autoComplete={auto} className="field mt-1" /></label>;
  return (
    <div className="mx-auto max-w-md space-y-4">
      <h1 className="text-2xl font-bold">Settings</h1>
      <p className="text-muted">{me.name} · {me.email}</p>
      {message && <p role="alert" className="text-bad">{message}</p>}
      <form className="card space-y-3" onSubmit={(e) => submit(e, "password")}>
        <h2 className="font-semibold">Change password</h2>
        {password("current", "Current password", "current-password")}
        {password("password", "New password (10+ characters)", "new-password")}
        <button className="btn">Change and sign out everywhere</button>
      </form>
      <div className="card space-y-2"><h2 className="font-semibold">Your data</h2><button className="btn-ghost" onClick={download}>Download my data</button></div>
      <form className="card space-y-3" onSubmit={(e) => submit(e, "delete")}>
        <h2 className="font-semibold text-bad">Delete account</h2>
        {password("current", "Current password", "current-password")}
        <button className="btn !bg-red-700">Delete my account</button>
      </form>
    </div>
  );
}
