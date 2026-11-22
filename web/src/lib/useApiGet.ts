import { useEffect, useState } from "react";
import { api, ApiError } from "./api";

export interface ApiState<T> { data?: T; error?: ApiError; loading: boolean }

/** GET an /api/v1 path (null = do nothing); re-fetches when the path changes and keeps ApiError.rule for callers. */
export function useApiGet<T>(path: string | null): ApiState<T> {
  const [s, setS] = useState<ApiState<T>>({ loading: path !== null });
  useEffect(() => {
    if (path === null) { setS({ loading: false }); return; }
    let live = true;
    setS({ loading: true });
    api<T>("GET", path)
      .then((data) => live && setS({ data, loading: false }))
      .catch((e) => live && setS({ error: e instanceof ApiError ? e : new ApiError(0, "error", String(e)), loading: false }));
    return () => { live = false; };
  }, [path]);
  return s;
}
