"use client";
import { Workspace } from "@/components/workspace";

export default function Page() {
  return (
    <div className="space-y-4">
      <h1 className="text-2xl font-bold">Playground</h1>
      <Workspace storageKey="playground" />
    </div>
  );
}
