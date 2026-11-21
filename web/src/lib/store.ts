import { useSyncExternalStore } from "react";

/** Minimal external store: get/set/subscribe plus a React hook. */
export function createStore<T>(initial: T) {
  let value = initial;
  const listeners = new Set<() => void>();
  const get = () => value;
  const set = (v: T | ((prev: T) => T)) => {
    value = typeof v === "function" ? (v as (p: T) => T)(value) : v;
    listeners.forEach((l) => l());
  };
  const subscribe = (l: () => void) => { listeners.add(l); return () => { listeners.delete(l); }; };
  const use = () => useSyncExternalStore(subscribe, get, get);
  return { get, set, subscribe, use };
}
