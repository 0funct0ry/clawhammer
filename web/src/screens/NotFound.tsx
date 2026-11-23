import { PageContainer } from "../components/layout/PageContainer";
import { Button } from "../components/ui/Button";
import { Card } from "../components/ui/Card";
import { EmptyState } from "../components/ui/EmptyState";
import { useNavigate } from "../router/hooks";

/** Mockup 404 page: a Card with "Page not found", the access hint and a "Back to dashboard" button. `agentOff` adds the line explaining that agent pages are absent, not disabled. */
export function NotFound({ agentOff }: { agentOff?: boolean }) {
  const navigate = useNavigate();
  return (
    <PageContainer size="narrow">
      <Card>
        <EmptyState icon="search" title="Page not found" description={<>The page does not exist, or you do not have access to it.{agentOff && <p className="mb-0">Agent features are off on this instance, so their pages are absent rather than disabled.</p>}</>}
          action={<Button onClick={() => navigate("/")}>Back to dashboard</Button>} />
      </Card>
    </PageContainer>
  );
}
