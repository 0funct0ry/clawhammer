import { lazy, Suspense, type ReactNode } from "react";
import type { Params } from "./router/match";
import { Admin } from "./screens/Admin";
import { AgentProfile } from "./screens/AgentProfile";
import { AgentsList } from "./screens/AgentsList";
import { Home } from "./screens/Home";
import { IssueDetail } from "./screens/IssueDetail";
import { GlobalIssues } from "./screens/GlobalIssues";
import { Explore } from "./screens/Explore";
import { Starred } from "./screens/Starred";
import { NewIssue } from "./screens/NewIssue";
import { RepoLabels } from "./screens/RepoLabels";
import { RepoMilestones } from "./screens/RepoMilestones";
import { GlobalMilestones } from "./screens/GlobalMilestones";
import { NewOrg } from "./screens/NewOrg";
import { NewRepo } from "./screens/NewRepo";
import { GlobalPulls } from "./screens/GlobalPulls";
import { IssueList } from "./screens/IssueList";
import { Leases } from "./screens/Leases";
import { OrgSettings } from "./screens/OrgSettings";
import { OrgMembers } from "./screens/OrgMembers";
import { OrgTeams } from "./screens/OrgTeams";
import { OwnerPage } from "./screens/OwnerPage";
import { TeamPage } from "./screens/TeamPage";
import { PullDetail } from "./screens/PullDetail";
import { PullList } from "./screens/PullList";
import { PipelineEditor } from "./screens/PipelineEditor";
import { UploadFiles } from "./screens/UploadFiles";
import { Transfers } from "./screens/Transfers";
import { ForkRepo } from "./screens/ForkRepo";
import { EditFile } from "./screens/EditFile";
import { RepoBlame } from "./screens/RepoBlame";
import { RepoBlob } from "./screens/RepoBlob";
import { RepoActivity } from "./screens/RepoActivity";
import { RepoBranches } from "./screens/RepoBranches";
import { RepoCode } from "./screens/RepoCode";
import { RepoCommit } from "./screens/RepoCommit";
import { RepoCompare } from "./screens/RepoCompare";
import { RepoCommits } from "./screens/RepoCommits";
import { RepoSettings } from "./screens/RepoSettings";
import { Register } from "./screens/Register";
import { PipelinePage } from "./screens/PipelinePage";
import { UserSettings } from "./screens/UserSettings";
import { Setup } from "./screens/Setup";
import { SignIn } from "./screens/SignIn";

// Dev-only gallery: its own chunk, so the editors and every primitive stay out of the initial bundle.
// Run screens (log viewer, graph, dialogs) load on first visit to keep the initial bundle under its budget (SPEC §19.6).
const RunDetail = lazy(() => import("./screens/RunDetail").then((m) => ({ default: m.RunDetail })));
const Notifications = lazy(() => import("./screens/Notifications").then((m) => ({ default: m.Notifications })));
const Releases = lazy(() => import("./screens/Releases").then((m) => ({ default: m.Releases })));
const NewRelease = lazy(() => import("./screens/NewRelease").then((m) => ({ default: m.NewRelease })));
const ReleaseDetail = lazy(() => import("./screens/ReleaseDetail").then((m) => ({ default: m.ReleaseDetail })));
const RunList = lazy(() => import("./screens/RunList").then((m) => ({ default: m.RunList })));
const ComponentGallery = lazy(() => import("./gallery/ComponentGallery").then((m) => ({ default: m.ComponentGallery })));

export interface Route { pattern: string; bare?: boolean; render: (p: Params) => ReactNode }
const o = (p: Params) => ({ owner: p.owner, repo: p.repo });

const NewMigrate = lazy(() => import("./screens/NewMigrate").then((m) => ({ default: m.NewMigrate })));
const MigrationProgress = lazy(() => import("./screens/MigrationProgress").then((m) => ({ default: m.MigrationProgress })));
const MigrationsList = lazy(() => import("./screens/MigrationsList").then((m) => ({ default: m.MigrationsList })));

/** Route table (SPEC §19.3), matched top to bottom. `bare` routes render without the app shell. Global /issues and /pulls search every Repository you can read; /runs and /leases are empty states until their back ends exist. */
export const routes: Route[] = [
  { pattern: "/setup", bare: true, render: () => <Setup /> },
  { pattern: "/sign-in", bare: true, render: () => <SignIn /> },
  { pattern: "/register", bare: true, render: () => <Register /> },
  { pattern: "/settings", render: () => <UserSettings /> },
  { pattern: "/settings/:section", render: (p) => <UserSettings section={p.section} /> },
  { pattern: "/", render: () => <Home /> },
  { pattern: "/admin", render: () => <Admin /> },
  { pattern: "/admin/:section", render: (p) => <Admin section={p.section} /> },
  { pattern: "/issues", render: () => <GlobalIssues /> },
  { pattern: "/pulls", render: () => <GlobalPulls /> },
  { pattern: "/milestones", render: () => <GlobalMilestones /> },
  { pattern: "/explore", render: () => <Explore kind="repos" /> },
  { pattern: "/explore/repos", render: () => <Explore kind="repos" /> },
  { pattern: "/explore/users", render: () => <Explore kind="users" /> },
  { pattern: "/explore/orgs", render: () => <Explore kind="orgs" /> },
  { pattern: "/new/repo", render: () => <NewRepo /> },
  { pattern: "/new/org", render: () => <NewOrg /> },
  { pattern: "/new/migrate", render: () => <Suspense fallback={null}><NewMigrate /></Suspense> },
  { pattern: "/migrations", render: () => <Suspense fallback={null}><MigrationsList /></Suspense> },
  { pattern: "/migrations/:id", render: (p) => <Suspense fallback={null}><MigrationProgress id={p.id} /></Suspense> },
  { pattern: "/runs", render: () => <Suspense fallback={null}><RunList /></Suspense> },
  { pattern: "/agents", render: () => <AgentsList /> },
  { pattern: "/leases", render: () => <Leases /> },
  { pattern: "/notifications", render: () => <Suspense fallback={null}><Notifications /></Suspense> },
  { pattern: "/-/transfers", render: () => <Transfers /> },
  { pattern: "/-/starred", render: () => <Starred /> },
  { pattern: "/-/components", render: () => <Suspense fallback={null}><ComponentGallery /></Suspense> },
  { pattern: "/:owner/-/agents", render: (p) => <AgentsList owner={p.owner} /> },
  { pattern: "/:owner/-/agents/:slug", render: (p) => <AgentProfile owner={p.owner} slug={p.slug} /> },
  { pattern: "/:owner/-/settings", render: (p) => <OrgSettings org={p.owner} /> },
  { pattern: "/:owner/-/settings/:section", render: (p) => <OrgSettings org={p.owner} section={p.section} /> },
  { pattern: "/:owner/-/members", render: (p) => <OrgMembers org={p.owner} /> },
  { pattern: "/:owner/-/teams", render: (p) => <OrgTeams org={p.owner} /> },
  { pattern: "/:owner/-/teams/:team", render: (p) => <TeamPage org={p.owner} team={p.team} /> },
  { pattern: "/:owner", render: (p) => <OwnerPage owner={p.owner} /> },
  { pattern: "/:owner/:repo", render: (p) => <RepoCode {...o(p)} /> },
  { pattern: "/:owner/:repo/tree/*", render: (p) => <RepoCode {...o(p)} rest={p["*"]} /> },
  { pattern: "/:owner/:repo/blob/*", render: (p) => <RepoBlob {...o(p)} rest={p["*"]} /> },
  { pattern: "/:owner/:repo/blame/*", render: (p) => <RepoBlame {...o(p)} rest={p["*"]} /> },
  { pattern: "/:owner/:repo/commits", render: (p) => <RepoCommits {...o(p)} /> },
  { pattern: "/:owner/:repo/commits/*", render: (p) => <RepoCommits {...o(p)} rest={p["*"]} path={new URLSearchParams(window.location.search).get("path") ?? ""} /> },
  { pattern: "/:owner/:repo/commit/:sha", render: (p) => <RepoCommit {...o(p)} sha={p.sha} /> },
  { pattern: "/:owner/:repo/compare", render: (p) => <RepoCompare {...o(p)} /> },
  { pattern: "/:owner/:repo/compare/*", render: (p) => <RepoCompare {...o(p)} range={p["*"]} /> },
  { pattern: "/:owner/:repo/activity", render: (p) => <RepoActivity {...o(p)} /> },
  { pattern: "/:owner/:repo/branches", render: (p) => <RepoBranches {...o(p)} /> },
  { pattern: "/:owner/:repo/tags", render: (p) => <RepoBranches {...o(p)} kind="tags" /> },
  { pattern: "/:owner/:repo/issues", render: (p) => <IssueList {...o(p)} /> },
  { pattern: "/:owner/:repo/issues/new", render: (p) => <NewIssue {...o(p)} /> },
  { pattern: "/:owner/:repo/labels", render: (p) => <RepoLabels {...o(p)} /> },
  { pattern: "/:owner/:repo/milestones", render: (p) => <RepoMilestones {...o(p)} /> },
  { pattern: "/:owner/:repo/issues/:n", render: (p) => <IssueDetail {...o(p)} n={Number(p.n)} /> },
  { pattern: "/:owner/:repo/pulls", render: (p) => <PullList {...o(p)} /> },
  { pattern: "/:owner/:repo/pulls/:n", render: (p) => <PullDetail {...o(p)} n={Number(p.n)} /> },
  { pattern: "/:owner/:repo/pulls/:n/:tab", render: (p) => <PullDetail {...o(p)} n={Number(p.n)} tab={p.tab} /> },
  { pattern: "/:owner/:repo/runs", render: (p) => <Suspense fallback={null}><RunList {...o(p)} /></Suspense> },
  { pattern: "/:owner/:repo/runs/pipelines/:stem", render: (p) => <PipelinePage {...o(p)} stem={decodeURIComponent(p.stem)} /> },
  { pattern: "/:owner/:repo/runs/:n", render: (p) => <Suspense fallback={null}><RunDetail {...o(p)} n={p.n} /></Suspense> },
  { pattern: "/:owner/:repo/runs/:n/jobs/:jobId", render: (p) => <Suspense fallback={null}><RunDetail {...o(p)} n={p.n} job={p.jobId} /></Suspense> },
  { pattern: "/:owner/:repo/releases", render: (p) => <Suspense fallback={null}><Releases {...o(p)} /></Suspense> },
  { pattern: "/:owner/:repo/releases/new", render: (p) => <Suspense fallback={null}><NewRelease {...o(p)} /></Suspense> },
  { pattern: "/:owner/:repo/releases/latest", render: (p) => <Suspense fallback={null}><ReleaseDetail {...o(p)} /></Suspense> },
  { pattern: "/:owner/:repo/releases/tag/*", render: (p) => <Suspense fallback={null}><ReleaseDetail {...o(p)} tag={decodeURIComponent(p["*"])} /></Suspense> },
  { pattern: "/:owner/:repo/releases/edit/*", render: (p) => <Suspense fallback={null}><NewRelease {...o(p)} tag={decodeURIComponent(p["*"])} /></Suspense> },
  { pattern: "/:owner/:repo/pipeline/edit", render: (p) => <PipelineEditor {...o(p)} /> },
  { pattern: "/:owner/:repo/fork", render: (p) => <ForkRepo {...o(p)} /> },
  { pattern: "/:owner/:repo/edit/*", render: (p) => <EditFile {...o(p)} mode="edit" rest={p["*"]} /> },
  { pattern: "/:owner/:repo/upload/*", render: (p) => <UploadFiles {...o(p)} rest={p["*"]} /> },
  { pattern: "/:owner/:repo/new/*", render: (p) => <EditFile {...o(p)} mode="new" rest={p["*"]} /> },
  { pattern: "/:owner/:repo/leases", render: (p) => <Leases {...o(p)} /> },
  { pattern: "/:owner/:repo/settings", render: (p) => <RepoSettings {...o(p)} /> },
  { pattern: "/:owner/:repo/settings/:section", render: (p) => <RepoSettings {...o(p)} section={p.section} /> },
];
