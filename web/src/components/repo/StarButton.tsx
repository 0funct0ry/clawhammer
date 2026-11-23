import { useState } from "react";
import { Icon } from "../../icons/Icon";
import { api } from "../../lib/api";
import { Button } from "../ui/Button";

/**
 * Star toggle with the star count (mockup: Star ⟨n⟩). Updates optimistically and reverts when the request fails.
 * Props: `owner`/`repo` address the Repository, `stars`/`starred` are the loaded values, `signedIn` false disables
 * the button with a hint. `onChange` reports the new state so the parent can keep its copy in sync.
 */
export function StarButton({ owner, repo, stars, starred, signedIn, onChange }: {
  owner: string; repo: string; stars: number; starred: boolean; signedIn: boolean; onChange?: (starred: boolean, stars: number) => void;
}) {
  const [state, setState] = useState({ stars, starred });
  const [busy, setBusy] = useState(false);
  const toggle = async () => {
    const next = { starred: !state.starred, stars: state.stars + (state.starred ? -1 : 1) };
    const prev = state;
    setState(next);
    setBusy(true);
    try {
      await api(state.starred ? "DELETE" : "PUT", `/user/starred/${encodeURIComponent(owner)}/${encodeURIComponent(repo)}`);
      onChange?.(next.starred, next.stars);
    } catch {
      setState(prev);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Button variant="outline" size="sm" disabled={!signedIn || busy} title={signedIn ? undefined : "Sign in to star"} aria-pressed={state.starred} aria-label={state.starred ? "Unstar" : "Star"} onClick={toggle}>
      <Icon name="star" size={14} fill={state.starred ? "currentColor" : "none"} /> {state.starred ? "Starred" : "Star"}
      <span className="rounded-full bg-muted px-1.5 text-[11px] text-muted-foreground">{state.stars}</span>
    </Button>
  );
}
