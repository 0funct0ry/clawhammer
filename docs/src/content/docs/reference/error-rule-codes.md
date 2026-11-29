---
title: "Error rule codes"
---

This page lists rule codes as they are added. Pipeline validation codes (`parse.*`, `job.*`, `expr.*`, `trigger.*` and the rest) have their own generated page: [Pipeline validation codes](/reference/pipeline-validation-codes/).

## Collaboration (M10.5)

| Code | Meaning |
|---|---|
| `bulk.size` | A bulk update must select between 1 and 100 items. |
| `issue.lock_reason` | Lock reason must be off-topic, too heated, resolved or spam. |
| `issue.pin_kind` | Only Issues can be pinned. |
| `issue.pin_limit` | A Repository can pin at most 3 Issues. |
| `issue.transfer_same` / `issue.transfer_denied` / `issue.transfer_kind` | Transfer needs a different Repository, write access on both, and an Issue (not a Pull Request). |
| `issue.delete_denied` / `issue.delete_kind` | Deleting needs admin access and an Issue; close a Pull Request instead. |
| `pull.strategy` | That merge strategy is not enabled for this Repository. |
| `pull.path` | A file path is required. |
| `feature.disabled` | The Issues or Pull Requests feature is switched off for this Repository (404). |
