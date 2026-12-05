import { useEffect, useState } from "react";

export interface FetchState<T> { data?: T; error?: string; loading: boolean }

/** Typed GET of a JSON endpoint; re-fetches when `url` changes. */
export function useFetch<T>(url: string): FetchState<T> {
  const [state, setState] = useState<FetchState<T>>({ loading: true });
  useEffect(() => {
    let live = true;
    setState({ loading: true });
    fetch(url, { headers: { Accept: "application/json" } })
      .then((r) => (r.ok ? (r.json() as Promise<T>) : Promise.reject(new Error(`${r.status} ${r.statusText}`))))
      .then((data) => live && setState({ data, loading: false }))
      .catch((e: Error) => live && setState({ error: e.message, loading: false }));
    return () => { live = false; };
  }, [url]);
  return state;
}

export interface Meta { version: string; commit: string; features: { agents: boolean }; mcp?: { enabled: boolean; path: string }; ssh?: { host: string; host_key_fingerprint: string; host_key_type: string } }
export const useMeta = () => useFetch<Meta>("/api/v1/meta");
