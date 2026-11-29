---
title: "Skipping Runs"
---

Put one of these markers anywhere in the message of a push's tip commit, or in a pull request's head commit message or title, to start no Run for it. Matching ignores case.

- `[skip ci]`
- `[ci skip]`
- `[no ci]`
- `[skip clawhammer]`
- `[clawhammer skip]`

```text
Update the README [skip ci]
```

The markers apply to pushes, tags and pull request events (opened, new commits, reopened, ready for review). They do **not** apply to a manual start or a re-run.

Other cases that create no Run: the Repository is archived or deleted, the Pipelines feature is off for the Repository, the Pipeline file is invalid (a red `clawhammer/pipelines` status explains why), the Pipeline's `on` list does not match, or the push moved more than three refs at once and this one was not among the first three.

A skipped commit has no status for that Pipeline, so a required check on it stays pending. Merge such a pull request with a commit that runs, or have a site administrator bypass the rule.
