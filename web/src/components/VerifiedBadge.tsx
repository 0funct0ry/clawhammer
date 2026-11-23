import { Chip } from "./Chip";

/**
 * Signature badge for a commit (SPEC §10.2): "Verified" when the signing key belongs to the
 * committer, "Unverified" when a signature exists but could not be trusted, nothing for an
 * unsigned commit. `state` is the `verification` field of the commit documents.
 */
export function VerifiedBadge({ state }: { state?: "verified" | "unverified" }) {
  if (state === "verified") return <Chip tone="ok">Verified</Chip>;
  if (state === "unverified") return <Chip tone="straw">Unverified</Chip>;
  return null;
}
