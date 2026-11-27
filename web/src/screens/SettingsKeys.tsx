import { Box } from "../components/Box";
import { GpgKeysPanel } from "./GpgKeysPanel";
import { SshKeysPanel } from "./SshKeysPanel";

/** Settings › SSH and GPG keys: both on one page as two boxes. */
export function SettingsKeys() {
  return (
    <>
      <Box title="SSH keys"><SshKeysPanel /></Box>
      <Box title="GPG keys"><GpgKeysPanel /></Box>
    </>
  );
}
