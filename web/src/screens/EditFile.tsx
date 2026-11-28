import { EmptyState } from "../components/EmptyState";
import { RepoHead } from "../parts/RepoHead";

/**
 * `/{owner}/{repo}/edit/*` and `/new/*`: the web file editor. Web editing arrives in M11; until then the Repository header
 * over an empty state naming the path. `rest` is `ref/path`; `mode` is "edit" or "new".
 */
export function EditFile({ owner, repo, rest, mode }: { owner: string; repo: string; rest?: string; mode: "edit" | "new" }) {
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="code" />
      <EmptyState title={mode === "new" ? "New file is not available yet" : `Editing ${rest ?? "a file"} is not available yet`}
        hint="Editing and creating files in the browser, with a commit dialog, arrives with Repository lifecycle." />
    </div>
  );
}
