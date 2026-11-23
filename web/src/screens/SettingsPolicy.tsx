import { EmptyState } from "../components/EmptyState";

/** Repository settings › Agents and policy*. The Autonomy Policy editor arrives with Agents (M22); until then an empty state. */
export function SettingsPolicy() {
  return (
    <>
      <h2 className="h1" style={{ fontSize: 17 }}>Agents and policy</h2>
      <EmptyState title="No Autonomy Policy" hint="Agents follow the instance default policy. A Repository policy can be set once Agents are available." />
    </>
  );
}
