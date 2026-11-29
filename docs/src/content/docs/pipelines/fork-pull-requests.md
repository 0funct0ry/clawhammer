---
title: "Fork pull requests"
---

Running a Pipeline executes code from the pull request. For a pull request from a **fork**, that code comes from someone who may not have write access to the target Repository, so clawhammer does not run it until a maintainer approves.

## The rule

A `pull_request` Run **needs approval** when the head Repository differs from the base Repository *and* the pull request author does not have write access to the base Repository. Such a Run is created with its Jobs blocked ("waiting for approval"). Nothing is cloned or started.

A User with write access releases it with **Approve and run** (on the Run page or the pull request's Checks tab), `clawhammer run approve N`, or `POST /api/v1/repos/{o}/{r}/runs/{n}/approve`. **Cancel** (shown as *Reject*) rejects it: the Run completes as `cancelled` with the reason `rejected`.

- Every new commit on the fork's branch creates a **new Run that needs approval again**.
- Pull requests from branches in the same Repository, and fork pull requests by Users who have write access, run immediately.
- **Re-running** an approved Run counts as approval. A Run that was never approved can only be approved.
- While a Run waits, its commit status is *pending* ("Waiting for approval") and a required check on it is pending.

## What the Runner can do with a fork

The checkout always reads the base Repository's `refs/pull/N/head`, never the fork. The job's clone token reads that one Repository only and is revoked when the Job ends. Secrets and Variables are not available yet; when they arrive, fork pull request Runs will not receive Secrets.
