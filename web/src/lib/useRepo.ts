import { useEffect, useState } from "react";
import { api, ApiError } from "./api";
import { errorText } from "./errorText";
import type { RepoResponse } from "./repos";

export interface RepoState { data?: RepoResponse; status: "loading" | "ok" | "missing" | "error"; error?: string }

/** Loads GET /repos/{owner}/{name}; `missing` means 404 (unknown or not visible). */
export function useRepo(owner: string, name: string): RepoState {
  const [s, setS] = useState<RepoState>({ status: "loading" });
  useEffect(() => {
    let live = true;
    setS({ status: "loading" });
    api<RepoResponse>("GET", `/repos/${encodeURIComponent(owner)}/${encodeURIComponent(name)}`)
      .then((data) => live && setS({ data, status: "ok" }))
      .catch((e) => live && setS({ status: e instanceof ApiError && e.status === 404 ? "missing" : "error", error: errorText(e) }));
    return () => { live = false; };
  }, [owner, name]);
  return s;
}
