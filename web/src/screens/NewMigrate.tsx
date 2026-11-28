import { PageContainer } from "../components/layout/PageContainer";
import { EmptyState } from "../components/ui/EmptyState";

/** "Migrate a Repository" page shell (`/new/migrate`). Importing from Git, GitHub, Gitea/Forgejo or GitLab arrives with Mirrors and migration (M18); until then this is an empty state and the menu entry is hidden. */
export function NewMigrate() {
  return (
    <PageContainer size="default">
      <h1 className="mb-1 mt-0 text-xl font-bold tracking-tight">Migrate a Repository</h1>
      <EmptyState icon="mirror" title="Migration is not available yet" description="Import history, Issues, Pull Requests, labels and releases from another host. This arrives in a later release." />
    </PageContainer>
  );
}
