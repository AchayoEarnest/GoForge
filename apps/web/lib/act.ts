"use client";
import { useState } from "react";
import { api } from "./api";

/** Posts a change, then reloads; errors are returned for display. */
export function useAction() {
  const [error, setError] = useState("");
  async function act(path: string, body: unknown = {}) {
    setError("");
    try {
      await api(path, body);
      window.location.reload();
    } catch (e) {
      setError((e as Error).message);
    }
  }
  return { act, error };
}
