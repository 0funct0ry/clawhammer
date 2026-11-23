import { useSession } from "../lib/session";
import { useTheme } from "../lib/useTheme";
import { Button } from "../components/ui/Button";
import { EmptyState } from "../components/ui/EmptyState";
import { GallerySamples } from "./GallerySamples";
import { ThemePane } from "./ThemePane";

/** Dev-only component gallery at /-/components (dev builds, and site administrators in production). Shows every primitive and editor in light and dark side by side, with a toggle for the page theme. */
export function ComponentGallery() {
  const { user } = useSession();
  const [, toggle] = useTheme();
  if (!import.meta.env.DEV && !user?.is_site_admin) return <EmptyState icon="lock" title="Not found" description="The component gallery is only available to site administrators." />;
  return (
    <div className="mx-auto max-w-[1500px] p-6">
      <div className="mb-4 flex items-center gap-3">
        <h1>Components</h1>
        <span className="text-muted-foreground">Every building block of the design, in both themes.</span>
        <Button variant="outline" size="sm" className="ml-auto" onClick={toggle}>Toggle page theme</Button>
      </div>
      <div className="flex flex-col gap-4 xl:flex-row">
        <ThemePane theme="light"><GallerySamples /></ThemePane>
        <ThemePane theme="dark"><GallerySamples /></ThemePane>
      </div>
    </div>
  );
}
