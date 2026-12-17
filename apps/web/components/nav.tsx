"use client";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { useEffect, useState } from "react";
import { api } from "@/lib/api";

const links = [["/dashboard", "Dashboard"], ["/learn", "Learn"], ["/playground", "Playground"], ["/challenges", "Challenges"], ["/projects", "Projects"], ["/classes", "Classes"], ["/competitions", "Compete"], ["/leaderboard", "Leaderboard"], ["/certificates", "Certificates"], ["/compare", "Compare"], ["/settings", "Settings"]];

export function Nav() {
  const path = usePathname();
  const [signedIn, setSignedIn] = useState(false);
  const [unread, setUnread] = useState(0);
  const [admin, setAdmin] = useState(false);
  useEffect(() => {
    api<{ read: boolean }[]>("/notifications").then((n) => { setSignedIn(true); setUnread(n.filter((x) => !x.read).length); }, () => setSignedIn(false));
    api<{ role: string }>("/auth/me").then((u) => setAdmin(u.role === "admin"), () => setAdmin(false));
  }, [path]);

  function toggleTheme() {
    const next = document.documentElement.dataset.theme === "dark" ? "light" : "dark";
    document.documentElement.dataset.theme = next;
    try { localStorage.setItem("theme", next); } catch { /* storage may be blocked */ }
    window.dispatchEvent(new Event("themechange"));
  }

  async function signOut() {
    await api("/auth/logout", {});
    window.location.assign("/");
  }

  return (
    <header className="border-b border-line bg-surface">
      <nav aria-label="Main" className="mx-auto flex max-w-7xl flex-wrap items-center gap-x-5 gap-y-2 px-4 py-3 text-sm">
        <Link href="/" className="font-mono text-base font-bold">Go<span className="text-accent">Forge</span></Link>
        {signedIn && [...links, ...(admin ? [["/admin", "Admin"]] : [])].map(([href, label]) => (
          <Link key={href} href={href} aria-current={path.startsWith(href) ? "page" : undefined}
            className={path.startsWith(href) ? "font-semibold text-accent" : "text-muted hover:text-text"}>{label}</Link>
        ))}
        <div className="ml-auto flex gap-2">
          {signedIn && <Link className="btn-ghost" href="/notifications">Alerts{unread > 0 && <span className="ml-1 rounded-full bg-blue-600 px-2 text-xs text-white">{unread}</span>}</Link>}
          <button className="btn-ghost" onClick={toggleTheme}>Theme</button>
          {signedIn ? <button className="btn-ghost" onClick={signOut}>Sign out</button> : <Link className="btn" href="/login">Sign in</Link>}
        </div>
      </nav>
    </header>
  );
}
