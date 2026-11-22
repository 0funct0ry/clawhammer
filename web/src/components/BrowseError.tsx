import { ApiError } from "../lib/api";
import { EmptyState } from "./EmptyState";
import { Link } from "../router/Link";

/** Error panel for a code-browser request: names the rule and says what to do (SPEC §19.5). */
export function BrowseError({ error, home }: { error: ApiError; home: string }) {
  const gone = error.rule === "repo.ref_not_found" || error.rule === "repo.path_not_found";
  return (
    <EmptyState
      title={gone ? "Not found at this ref" : "Could not load"}
      hint={<>{error.message} <code>{error.rule}</code></>}
      action={gone ? <Link to={home}>Back to the default branch</Link> : undefined}
    />
  );
}
