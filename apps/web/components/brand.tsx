import Link from "next/link";

export function Brand() {
  return (
    <Link href="/" className="flex items-center gap-2.5 font-bold tracking-tight" aria-label="GoForge Academy home">
      <span aria-hidden="true" className="grid h-8 w-8 place-items-center rounded-lg bg-accent font-mono text-sm font-extrabold text-on-accent">Go</span>
      <span className="text-lg">GoForge</span>
    </Link>
  );
}
