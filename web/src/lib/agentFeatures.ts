import { createStore } from "./store";
import { toast } from "../components/toastBus";

const KEY = "cwh-agents";
const read = () => { try { return localStorage.getItem(KEY) !== "off"; } catch { return true; } };

/**
 * Demo switch from the mockup's top bar ("off means absent"). It only drives
 * mock screens; the server still reports features.agents=false until M20.
 */
export const agentStore = createStore<boolean>(read());

export function setShowAgents(v: boolean) {
  try { localStorage.setItem(KEY, v ? "on" : "off"); } catch { /* ignore */ }
  agentStore.set(v);
}

export function toggleAgents() {
  const next = !agentStore.get();
  setShowAgents(next);
  toast(next ? "Agent features on" : "Agent features off: every agent surface is now absent");
}

export function useShowAgents(): [boolean, (v: boolean) => void] {
  return [agentStore.use(), setShowAgents];
}
