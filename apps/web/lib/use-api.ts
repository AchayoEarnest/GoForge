"use client";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { api, ApiError } from "./api";

/** Loads data once per path and sends signed-out visitors to the login page. */
export function useApi<T>(path: string) {
  const router = useRouter();
  const [data, setData] = useState<T>();
  const [error, setError] = useState("");
  useEffect(() => {
    let live = true;
    api<T>(path).then((d) => live && setData(d)).catch((e: Error) => {
      if (e instanceof ApiError && e.status === 401) router.replace("/login");
      else if (live) setError(e.message);
    });
    return () => { live = false; };
  }, [path, router]);
  return { data, error };
}
