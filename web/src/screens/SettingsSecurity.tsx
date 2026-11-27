import { Box } from "../components/Box";
import { EmptyState } from "../components/EmptyState";
import { ChangePasswordForm } from "./ChangePasswordForm";
import { SessionsPanel } from "./SessionsPanel";

/** Settings › Password and 2FA: change password, the sessions list with revoke, and the two-factor shell (arrives in M27). */
export function SettingsSecurity() {
  return (
    <>
      <Box title="Change password"><div style={{ padding: 14 }}><ChangePasswordForm /></div></Box>
      <Box title="Sessions"><SessionsPanel /></Box>
      <Box title="Two-factor authentication"><EmptyState title="Two-factor authentication is not available yet" hint="Authenticator apps and recovery codes arrive in a later release." /></Box>
    </>
  );
}
