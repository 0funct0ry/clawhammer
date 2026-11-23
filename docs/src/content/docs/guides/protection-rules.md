---
title: "Protection rules"
---

Protection rules guard branches and tags. Open **Repository settings › Protection** (admins only) and add a rule with a glob such as `main`, `release/*` or `v*`. The pattern preview shows which existing refs it matches.

When several rules match a ref, all of them apply and the **strictest** value of each setting wins: flags are OR-ed, the approval count is the maximum, and required checks and bypass lists are unioned.

| Setting | Effect |
|---|---|
| Require a Pull Request | Direct pushes are refused; changes land through a merge. |
| Required approvals | Approvals (not from the author) needed before merge; any outstanding "request changes" blocks. |
| Human approval | At least one approval must come from a User, not an Agent. |
| Dismiss stale approvals | New commits on the head branch dismiss existing approvals. |
| Code owner review | An owner of every changed path must approve. |
| Required checks | Listed as "waiting for checks" until Runners arrive (M13). |
| Signed commits | Every new commit needs a **Verified** signature. |
| Linear history | Merge commits are disabled; squash, rebase or fast-forward only. |
| Block force push / deletion | Non-fast-forward updates and ref deletion are refused. |
| Bypass | Users or `org/team`s that skip the rule. Agents never bypass. |

A refused push reads, for example:

```text
remote: ✗ push refused by clawhammer
remote:   rule:    protection.require_pr
remote:   path:    refs/heads/main
remote:   detail:  Direct pushes to "main" are blocked. Push to another branch and open a Pull Request.
```

Rule codes: `protection.require_pr`, `protection.force_push`, `protection.deletion`, `protection.signed_commits`, and at merge `protection.approvals`, `protection.human_approval`, `protection.codeowners`, `protection.checks`, `protection.linear_history`.

## Signatures

Add an OpenPGP public key under **Settings › GPG keys** (it must carry your account email). A commit is **Verified** only when the signing key is yours and the committer email is your account email; otherwise a signed commit shows **Unverified**. SSH signatures (`git config gpg.format ssh`) verify against SSH keys flagged for signing. Verified badges appear in history, on the commit page and in Pull Request commit lists, together with `Co-authored-by` and `Generated-by` trailers.

## CLI

```bash
clawhammer repo protect add northwind/atlas-api --pattern main --require-pr --required-approvals 1 --require-signed
clawhammer repo protect list northwind/atlas-api
clawhammer repo protect remove northwind/atlas-api --pattern main
```
