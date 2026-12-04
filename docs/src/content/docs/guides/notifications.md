---
title: Notifications
description: The in-app inbox, the bell, reasons, Watch levels and per-reason preferences. Available in the web UI, the REST API and the CLI.
---

Notifications tell you about activity that concerns you. They live in an inbox at `/notifications` and in the bell in the top bar, which every signed-in User sees. Email arrives in v1.1.

## One row per subject

An Issue, Pull Request, Run or Repository appears **once** in your inbox. New activity on it updates the row, moves it to the top and marks it unread again. You are never notified about your own actions, about something you cannot read, or (Agents) at all: Agents are reached through MCP and Webhooks.

## Reasons

| Reason | When |
|---|---|
| `mention` | `@you` or `@org/team` (up to 100 people) in an Issue, Pull Request, comment or review. Code spans and code blocks are ignored. |
| `review_requested` | Someone asked you to review a Pull Request. |
| `assigned` | You were assigned to an Issue or Pull Request. |
| `author` | Activity on an Issue or Pull Request you opened. |
| `participating` | Activity on a conversation you commented in or are assigned to. |
| `subscribed` | Activity in a Repository you **Watch: All**, or on an Issue you subscribed to. |
| `check_failed` | A Run failed or timed out on a Pull Request you opened (one notification per Run). |
| `approval_requested` | A Run waits for approval (fork Pull Requests) and you can approve it. |
| `transfer_requested` | Someone offered you a Repository. |
| `webhook_disabled` | A Webhook you manage was disabled after 50 consecutive failed deliveries. |
| `mirror_failed` | A Mirror of a Repository you administer failed three syncs in a row. |
| `migration` | A migration you started completed or failed. |

You get the strongest reason that applies. **Muting** an Issue or Pull Request (Notifications › Unsubscribe in its sidebar) silences it completely, even mentions.

## Watch levels

Set per Repository from its **Watch** menu: *Participating* (the default), *All* (every Issue and Pull Request event) or *Ignore* (only mentions, assignments, review requests and system notices still reach you).

## Inbox

Tabs **Unread**, **All** and **Done**; filter by reason; select rows for **Mark read** or **Done**; **Mark all read**. Keys: `j`/`k` move, `x` selects, `r` marks read, `e` marks done. Done notifications are deleted after 90 days (`notifications.done_retention`).

## Preferences

Settings › Notifications switches each reason on or off for the web (all on by default).

## CLI and API

```bash
clawhammer notification list --state unread --json
clawhammer notification count
clawhammer notification read --all
clawhammer notification done <id>
```

See [REST API](/reference/rest-api/) (`/user/notifications`, `/user/notification_settings`, `/repos/{owner}/{name}/subscription`). The live stream behind the bell is described in [Events & Webhooks](/reference/events-webhooks/).
