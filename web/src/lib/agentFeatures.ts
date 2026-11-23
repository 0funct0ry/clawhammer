import { createStore } from "./store";
import { toast } from "../components/toastBus";

const KEY = "cwh-agents";
// Production builds never show agent surfaces (features.agents is false until M20); dev builds
// keep the demo switch, on unless switched off.
const read = () => { if (!import.meta.env.DEV) return false; try { return localStorage.getItem(KEY) !== "off"; } catch { return true; } };

/**
 * Dev-only demo switch ("off means absent"). Production builds start with it off and have no
 * control to turn it on; the server reports features.agents=false until M20.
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
