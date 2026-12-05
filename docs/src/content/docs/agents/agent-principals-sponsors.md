---
title: "Agent Principals & Sponsors"
---

An **Agent** is a Principal of kind `agent`. Every Agent has a **Sponsor**: a User who is accountable for it. Agent features are off by default (`agents.enabled = false`); when off, every Agent surface is absent, not disabled.

## Turning agents on

1. Set `[agents] enabled = true` in the config file (site switch).
2. Each Organization (Organization settings › Agents) and each account (Account settings › Agents) has an "Agents enabled" switch, on by default once the site switch is on. Turning it off stops every Agent of that owner.

## Creating an Agent

Organization owners create Agents under **Organization settings › Agents**; a User creates personal Agents under **Account settings › Agents**. The CLI does the same:

```bash
clawhammer agent create scout --sponsor daniel --client claude-code --provider anthropic --model claude
clawhammer agent token create scout --name laptop
```

Required: a handle, a Sponsor (a member of the Organization; for a personal Agent, you) and a client. Optional: provider, model, description and capabilities (`read`, `issues.comment`, `issues.write`, `plans.propose`, `prs.open`, `prs.review`, `push`, `runs.trigger`, `merge`, `leases`, `trajectories.upload`; the default is all but `merge`).

The token (`cwh_agt_...`) is shown once. An Agent uses it as the Git password over HTTP, as a Bearer token for the API, or as the Bearer token of the MCP endpoint. The Sponsor can also add an SSH key for the Agent. Agents can never sign in to the web UI.

## What an Agent can do

Grant an Agent access to a Repository like any Principal (a direct collaborator grant or a Team). The result is always capped:

- never more than its **Sponsor** has on that Repository;
- internal visibility does not count as a grant for Agents;
- only what its declared capabilities allow (Git push needs `push`; an Agent is never a Repository admin);
- a **paused** Agent, an Agent whose Sponsor is disabled, and an Agent of an owner with Agents switched off cannot act at all.

Disabling a Sponsor pauses all their Agents until a Sponsor resumes them or assigns a new one.

Every denial of an Agent, and every write it is allowed, is recorded in the audit log with `on_behalf_of` set to the Sponsor. Site admins and Organization owners can filter the log by actor, action, decision, rule, Sponsor and time.

## Attribution

Pushes by an Agent must carry a trailer on every new commit:

```text
Generated-by: scout (anthropic/claude)
```

Otherwise the push is refused with `agent.generated_by_required` (`agents.require_generated_by_trailer`, default true). Commits with the trailer show a violet agent badge in history, blame and Pull Request commit lists; Pull Requests opened by an Agent show "Authored with @scout (claude-code)", and generated Release notes credit Agents separately, with their Sponsor.
