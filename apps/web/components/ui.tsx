import { Icon } from "@/components/icons";

export function Status({ error }: { error?: string }) {
  return error
    ? <p role="alert" className="card text-bad">{error}</p>
    : <p role="status" className="text-muted">Loading…</p>;
}

export const verdictText = (v: string) => v.replaceAll("_", " ");

const tone = {
  ok: "bg-[color-mix(in_srgb,var(--ok)_14%,transparent)] text-ok",
  amber: "bg-[color-mix(in_srgb,var(--amber)_16%,transparent)] text-amber",
  violet: "bg-[color-mix(in_srgb,var(--violet)_14%,transparent)] text-violet",
  bad: "bg-[color-mix(in_srgb,var(--bad)_14%,transparent)] text-bad",
  accent: "bg-[color-mix(in_srgb,var(--accent)_14%,transparent)] text-accent",
};
const difficultyTone: Record<string, keyof typeof tone> = { beginner: "ok", easy: "ok", intermediate: "amber", advanced: "violet" };

export function Pill({ tone: t, children }: { tone: keyof typeof tone; children: React.ReactNode }) {
  return <span className={`inline-flex items-center gap-1 rounded-full px-2.5 py-0.5 text-xs font-semibold capitalize ${tone[t]}`}>{children}</span>;
}

export function DifficultyBadge({ level }: { level: string }) {
  return <Pill tone={difficultyTone[level] ?? "accent"}>{level}</Pill>;
}

export function VerdictPill({ verdict }: { verdict: string }) {
  return <Pill tone={verdict === "accepted" ? "ok" : "bad"}>{verdictText(verdict)}</Pill>;
}

export function Stat({ icon, label, value, hint, tint = "accent" }: { icon: string; label: string; value: React.ReactNode; hint?: string; tint?: keyof typeof tone }) {
  return (
    <div className="card flex flex-col items-start gap-2 sm:flex-row sm:gap-3">
      <span className={`grid h-10 w-10 shrink-0 place-items-center rounded-xl ${tone[tint]}`}><Icon name={icon} size={20} /></span>
      <div className="min-w-0">
        <dt className="text-sm text-muted">{label}</dt>
        <dd className="text-2xl font-extrabold leading-tight">{value}</dd>
        {hint && <dd className="text-xs text-muted">{hint}</dd>}
      </div>
    </div>
  );
}

export function Empty({ title, children }: { title: string; children?: React.ReactNode }) {
  return (
    <div className="rounded-xl border border-dashed border-line p-6 text-center">
      <p className="font-semibold">{title}</p>
      {children && <div className="mt-1 text-sm text-muted">{children}</div>}
    </div>
  );
}
