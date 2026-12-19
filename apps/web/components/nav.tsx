"use client";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { useEffect, useState } from "react";
import { Brand } from "@/components/brand";
import { ThemeToggle } from "@/components/theme-toggle";
import { api } from "@/lib/api";

const links = [["/dashboard", "Dashboard"], ["/learn", "Learn"], ["/playground", "Playground"], ["/challenges", "Challenges"], ["/projects", "Projects"], ["/classes", "Classes"], ["/competitions", "Compete"], ["/leaderboard", "Leaderboard"], ["/certificates", "Certificates"], ["/compare", "Compare"], ["/settings", "Settings"]];

export function Nav() {
  const path = usePathname();
  const [signedIn, setSignedIn] = useState(false);
  const [unread, setUnread] = useState(0);
  const [admin, setAdmin] = useState(false);
  const [open, setOpen] = useState(false);
  useEffect(() => {
    api<{ read: boolean }[]>("/notifications").then((n) => { setSignedIn(true); setUnread(n.filter((x) => !x.read).length); }, () => setSignedIn(false));
    api<{ role: string }>("/auth/me").then((u) => setAdmin(u.role === "admin"), () => setAdmin(false));
    setOpen(false);
  }, [path]);

  async function signOut() {
    await api("/auth/logout", {});
    window.location.assign("/");
  }

  const items = signedIn ? [...links, ...(admin ? [["/admin", "Admin"]] : [])] : [];
  const link = (href: string, label: string, extra = "") => (
    <Link key={href} href={href} aria-current={path.startsWith(href) ? "page" : undefined}
      className={`rounded-lg px-2.5 py-1.5 text-sm font-medium transition ${extra} ${path.startsWith(href) ? "bg-surface-2 text-accent" : "text-muted hover:bg-surface-2 hover:text-text"}`}>{label}</Link>
  );

  return (
    <header className="sticky top-0 z-40 border-b border-line bg-surface/85 backdrop-blur">
      <nav aria-label="Main" className="mx-auto flex w-full max-w-none items-center gap-3 px-4 py-2.5 sm:px-6 lg:px-10 2xl:px-16">
        <Brand />
        <div className="ml-2 hidden min-w-0 flex-1 flex-wrap items-center gap-0.5 lg:flex">{items.map(([h, l]) => link(h, l))}</div>
        <div className="ml-auto flex items-center gap-2">
          {signedIn && (
            <Link href="/notifications" className="relative inline-flex h-9 w-9 items-center justify-center rounded-full border border-line text-muted transition hover:border-accent hover:text-accent"
              aria-label={unread > 0 ? `Alerts, ${unread} unread` : "Alerts"} title="Alerts">
              <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
                <path d="M6 9a6 6 0 1 1 12 0c0 6 2.5 7.5 2.5 7.5h-17S6 15 6 9Z" /><path d="M10 20a2 2 0 0 0 4 0" />
              </svg>
              {unread > 0 && <span className="absolute -right-1 -top-1 grid min-w-5 place-items-center rounded-full bg-accent px-1 text-[11px] font-bold leading-5 text-on-accent">{unread}</span>}
            </Link>
          )}
          <ThemeToggle />
          {signedIn
            ? <button className="btn-ghost hidden sm:inline-flex" onClick={signOut}>Sign out</button>
            : <><Link className="btn-ghost hidden sm:inline-flex" href="/login">Sign in</Link><Link className="btn" href="/register">Get started</Link></>}
          {signedIn && (
            <button type="button" className="inline-flex h-9 w-9 items-center justify-center rounded-full border border-line text-muted lg:hidden"
              aria-expanded={open} aria-controls="mobile-menu" aria-label={open ? "Close menu" : "Open menu"} onClick={() => setOpen(!open)}>
              <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" aria-hidden="true">
                {open ? <path d="M6 6l12 12M18 6 6 18" /> : <path d="M4 7h16M4 12h16M4 17h16" />}
              </svg>
            </button>
          )}
        </div>
      </nav>
      {signedIn && open && (
        <div id="mobile-menu" className="border-t border-line bg-surface px-4 py-3 lg:hidden">
          <div className="mx-auto grid max-w-none grid-cols-2 gap-1 sm:grid-cols-3">{items.map(([h, l]) => link(h, l, "py-2.5"))}</div>
          <button className="btn-ghost mt-3 w-full sm:hidden" onClick={signOut}>Sign out</button>
        </div>
      )}
    </header>
  );
}
