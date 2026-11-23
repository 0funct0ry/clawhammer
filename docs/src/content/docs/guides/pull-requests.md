---
title: Pull Requests and merging
description: Open a Pull Request from a branch, watch mergeability, and merge with a merge commit, squash, rebase or fast-forward, all done by the built-in merge engine with no working tree.
---

Pull Requests share one number sequence per Repository with Issues, so `#12` is unambiguous. Anyone who can read a Repository can open a Pull Request from one of its branches; merging needs **write** access. (Pull Requests from forks arrive with Repository forks in M11; reviews, CODEOWNERS and protection rules arrive in M9 and M10.)

## Open a Pull Request

- **Web:** push a branch, then Repository › Code › **Compare** `main...my-branch` › **Open Pull Request**, or Pull Requests › **Open Pull Request** (press `c`). The body is prefilled from `.clawhammer/pull_request_template.md` on the default branch. An empty title is taken from the first commit.
- **CLI:** `clawhammer pr create -R owner/repo -t "Add retry" --head my-branch` (`--head` defaults to the checked-out branch, `-D` opens a draft, `-F` fills the title from the commits).
- **Drafts** cannot be merged; mark them ready with **Ready for review** or `clawhammer pr ready 12`.

Writing `Fixes #N`, `Closes #N` or `Resolves #N` in the Pull Request body or in any of its commits closes that Issue when the Pull Request is merged into the default branch.

## The Pull Request page

The header has **Edit** (title), **Code ▾** (checkout commands) and "wants to merge N commits into `base` from `head`" with a copy button. Tabs: **Conversation**, **Commits**, **Checks** (a Job list and log, empty until Pipelines run in M13), **Files changed** and, with agent features on, **Trajectory**. Locking a conversation and Subscribe work as on Issues.

The **merge box** lists every requirement (checks, review, conflicts) and has a split merge button whose ▾ menu picks the strategy, a **Merge when checks pass** checkbox, **Delete branch after merge**, and *View command line instructions* with the equivalent commands. *Merge when checks pass* records the intent and strategy now; the automatic merge runs once Runs report success (M13).

## Mergeability

The merge engine merges the head into the base **entirely in memory** whenever either branch moves, so a push never waits for it. The merge box shows each requirement (open, not a draft, no conflicts, write access) and, when the engine finds conflicts, the list of files with the reason:

| Kind | Meaning |
|---|---|
| `content` | the same lines changed on both sides |
| `add_add` | a file was added on both sides with different content |
| `delete_modify` | deleted on one side, changed on the other |
| `rename_rename` | renamed differently on both sides |
| `rename_delete` | renamed on one side, deleted on the other |
| `mode` | file mode changed differently on both sides |
| `binary` | a binary file changed on both sides |

clawhammer never writes conflict markers into a Repository: to resolve a conflict, merge or rebase the base into your branch locally and push. When the history is so tangled that the common ancestors cannot be merged within five levels, the Pull Request stays `unknown` with the reason `merge.base_ambiguous`.

## Merge strategies

| Strategy | CLI | Result |
|---|---|---|
| Merge commit | `--strategy merge` | all commits kept, joined by a two-parent merge commit |
| Squash | `--strategy squash` | one commit on the base with the Pull Request's title and body |
| Rebase | `--strategy rebase` | each commit replayed onto the base; stops at the first conflicting commit |
| Fast-forward only | `--strategy ff` | the base moves to the head; refused when the base has new commits |

All strategies write tree and commit objects directly and move the base branch with **compare-and-swap**: if someone pushed to the base while you were merging, the merge is refused (`merge.base_moved`) instead of overwriting their work. The merge box passes the head SHA it showed, so a Pull Request that changed under you is refused too (`pull.head_changed`). **Delete the head branch** after merging is a checkbox, defaulting to the Repository setting (`PUT /pulls/settings` with `merge_strategies` and `delete_branch_on_merge`).

## REST

| Route | |
|---|---|
| `GET /repos/{o}/{r}/pulls?q=` | list (Issue search syntax, `is:pr` implied) |
| `POST /repos/{o}/{r}/pulls` | create (`head`, `base`, `title`, `body`, `draft`) |
| `GET /repos/{o}/{r}/pulls/{n}` | the Pull Request with its comments and timeline |
| `PATCH /repos/{o}/{r}/pulls/{n}` | `title`, `body`, `base`, `draft`, `state` (`open`/`closed`) |
| `GET /repos/{o}/{r}/pulls/{n}/status` | merge box: requirements, `mergeable`, `conflicts` |
| `GET /repos/{o}/{r}/pulls/{n}/compare` | commits and file diffs |
| `POST /repos/{o}/{r}/pulls/{n}/merge` | `strategy`, `title`, `message`, `delete_branch`, `expected_head` |
| `PUT` / `DELETE /repos/{o}/{r}/pulls/{n}/auto-merge` | arm (`strategy`) or cancel *Merge when checks pass* |
| `GET` / `PUT` / `DELETE /repos/{o}/{r}/pulls/{n}/viewed` | the files you marked as viewed at the current head (`path` in the body) |

Comments, reactions, labels and assignees use the `/issues/{n}` routes, because a Pull Request is an Issue of kind `pr`. Rule codes: `pull.*` and `merge.*` (for example `pull.draft`, `pull.exists`, `merge.conflict`, `merge.not_fast_forward`, `merge.base_moved`).

## CLI

`clawhammer pr list|create|view|diff|checkout|merge|ready|close`. `pr checkout 12` fetches the head branch with the built-in Git client and checks it out; no `git` binary is needed.

## Keyboard

`g p` Pull Requests, `c` open a Pull Request, `j`/`k` move, `o` open, `[` / `]` previous/next file in the Files changed tab, `r` reply.


## New Pull Request from Compare

The **Compare** page (`/{owner}/{repo}/compare/<base>...<head>`) is where Pull Requests are opened. Pick the base and compare branches, check the *Able to merge* status and the commits / files / contributors strip, then write a title (taken from the first commit when empty), a description (prefilled from `.clawhammer/pull_request_template.md`), choose *Create as draft* if wanted and pick reviewers, assignees, labels and a Milestone in the sidebar. `POST /api/v1/repos/{owner}/{repo}/pulls` accepts `labels`, `assignees`, `reviewers` and `milestone` alongside the title and branches; if one of those cannot be applied the Pull Request is still created and the response carries `warnings`.
