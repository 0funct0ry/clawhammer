import { createStore } from "./store";

/**
 * Whether agent features are on: the server's `features.agents` from GET /meta ("off means absent",
 * default off). It is set once at boot by `loadSession`; every Agent surface reads it with
 * `useShowAgents` and renders nothing while it is false.
 */
export const agentStore = createStore<boolean>(false);

/** Sets the flag; used at boot with the value of /meta, and by tests. */
export function setShowAgents(v: boolean) {
  agentStore.set(v);
}

export function useShowAgents(): [boolean, (v: boolean) => void] {
  return [agentStore.use(), setShowAgents];
}
