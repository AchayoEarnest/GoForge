"use client";
import { useParams } from "next/navigation";
import QRCode from "qrcode";
import { useEffect, useState } from "react";
import { Status } from "@/components/ui";
import { useApi } from "@/lib/use-api";

// Public verification page: it works without signing in.
export default function Page() {
  const { number } = useParams<{ number: string }>();
  const { data: c, error } = useApi<{ number: string; name: string; title: string; issuedAt: string }>(`/certificates/${encodeURIComponent(number)}`);
  const [qr, setQr] = useState("");
  const [url, setUrl] = useState("");
  useEffect(() => {
    setUrl(window.location.href);
    void QRCode.toDataURL(window.location.href, { margin: 1, width: 140 }).then(setQr);
  }, []);
  if (!c) return <Status error={error && "No certificate has this number."} />;
  return (
    <div className="space-y-4">
      <article className="mx-auto max-w-2xl space-y-4 rounded-xl border-4 border-double border-accent bg-surface p-10 text-center">
        <p className="font-mono font-bold">GoForge Academy</p>
        <h1 className="text-sm uppercase tracking-widest text-muted">Certificate of completion</h1>
        <p className="text-3xl font-bold">{c.name}</p>
        <p>completed all lessons of</p>
        <p className="text-xl font-semibold">{c.title}</p>
        <p className="text-sm text-muted">{new Date(c.issuedAt).toLocaleDateString()} · {c.number}</p>
        {/* eslint-disable-next-line @next/next/no-img-element */}
        {qr && <img src={qr} alt="QR code linking to this verification page" className="mx-auto rounded" width={140} height={140} />}
        <p className="break-all text-xs text-muted">{url}</p>
      </article>
      <p className="text-center print:hidden"><button className="btn" onClick={() => window.print()}>Print or save as PDF</button></p>
    </div>
  );
}
