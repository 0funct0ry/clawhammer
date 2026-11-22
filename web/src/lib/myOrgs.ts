import { useEffect } from "react";
import { api } from "./api";
import { createStore } from "./store";
import type { Org } from "./orgs";
import { useUser } from "./session";

const store = createStore<Org[]>([]);

/** Reloads the signed-in user's Organizations (GET /orgs) into the shared list used by the account switcher and New Repository. */
export function reloadOrgs() {
  return api<{ orgs: Org[] }>("GET", "/orgs").then((r) => store.set(r.orgs), () => store.set([]));
}

/** The signed-in user's Organizations; loads them once per sign-in and updates after `reloadOrgs()`. */
export function useMyOrgs(): Org[] {
  const user = useUser();
  const id = user?.id;
  useEffect(() => { if (id) void reloadOrgs(); else store.set([]); }, [id]);
  return store.use();
}
