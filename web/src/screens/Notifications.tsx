import { PageContainer } from "../components/layout/PageContainer";
import { Card } from "../components/ui/Card";
import { EmptyState } from "../components/ui/EmptyState";

/** `/notifications`: the notification inbox. Notifications arrive in M16, so this is the approved layout with a real empty state. */
export function Notifications() {
  return (
    <PageContainer size="default">
      <h1 className="mb-4 mt-0 text-xl font-bold tracking-tight">Notifications</h1>
      <Card><EmptyState icon="info" title="You're all caught up" description="Mentions, review requests and Run results will be listed here once Notifications are available." /></Card>
    </PageContainer>
  );
}
