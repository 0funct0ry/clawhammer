import { useEffect } from "react";
import { LEASES } from "../mock/data";
import { createStore } from "./store";

/** Seconds left per mock Lease (index-aligned with LEASES); ticks once a second while mounted anywhere. */
export const leaseStore = createStore<number[]>(LEASES.map((l) => l.left));
let timer: ReturnType<typeof setInterval> | undefined;
let users = 0;

export const mmss = (s: number) => `${Math.floor(s / 60)}m ${String(s % 60).padStart(2, "0")}s`;

export function useLeaseClock(): number[] {
  useEffect(() => {
    users++;
    if (!timer) timer = setInterval(() => leaseStore.set((xs) => xs.map((x) => Math.max(0, x - 1))), 1000);
    return () => { users--; if (!users && timer) { clearInterval(timer); timer = undefined; } };
  }, []);
  return leaseStore.use();
}
