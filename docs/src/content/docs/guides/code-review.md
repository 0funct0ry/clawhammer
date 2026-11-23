---
title: "Code review"
---

Review a Pull Request from its **Files** tab. Every step also works from the CLI.

## Inline comments and reviews

Click a line number to comment on it, or click one and Shift-click another to select a range. Line numbers are real buttons, so Tab and Enter work too. A comment is added to your **pending review**, which only you can see. A second button posts a single comment immediately.

When you are done, open the **Review changes** popover on the sticky toolbar (it also holds the file-tree toggle, a *N / M viewed* counter, *Hide whitespace* and Unified/Split). Write a summary and submit the review as:

- **Comment**: general feedback.
- **Approve**: you are happy with the changes.
- **Request changes**: feedback that must be addressed.

You cannot approve or request changes on your own Pull Request. Someone with write access can **dismiss** an approval or a change request. Replies stay in the thread; **Resolve conversation** hides the thread's call to action.

When the author pushes, comments move with their lines. A comment whose lines changed is marked **Outdated**.

## Suggestions

In the composer, **± Add suggestion** inserts a fence pre-filled with the selected lines:

````markdown
```suggestion
	return a + b
```
````

The author, or anyone with write access, can **Apply suggestion**, or **Add suggestion to batch** and then **Commit suggestions** to land several as one commit. Each suggester other than the committer is credited with a `Co-authored-by:` trailer. Suggestions on outdated or resolved threads, or in overlapping ranges, are refused.

## Code owners

clawhammer looks for a CODEOWNERS file on the base branch in `.clawhammer/CODEOWNERS`, then `CODEOWNERS`, then `docs/CODEOWNERS`. Patterns are gitignore-style and the last matching line wins. Owners are `@user`, `@org/team` or `@agent`.

```text
*.go            @alice
/docs/          @northwind/writers
docs/internal/  @bob
/build/logs/                      # no owner
```

Owners of the changed files are requested as reviewers when the Pull Request opens and again whenever it receives new commits. Owned files are marked in the file tree and the diff headers.

## From the command line

```bash
clawhammer pr review 12 --approve
clawhammer pr review 12 --request-changes --body "The retry loop never stops."
clawhammer pr review 12 --comment "Looks good overall"
clawhammer pr comment 12 --body "Why a global here?" --path internal/retry/backoff.go --line 42
clawhammer pr comment 12 --body "Needs a changelog entry"
```
