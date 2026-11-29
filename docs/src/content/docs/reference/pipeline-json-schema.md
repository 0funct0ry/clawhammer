---
title: "Pipeline JSON Schema"
---

The schema (JSON Schema draft 2020-12, `$id` `https://clawhammer.dev/schema/pipeline-v1.json`) is generated from the same Go model that parses Pipeline files, so it cannot drift from the validator. Its descriptions are the model's doc comments.

| Where | How |
|---|---|
| Your server | `GET /api/v1/schema/pipeline.json` (anonymous, with an `ETag`, cached for an hour) |
| The CLI | `clawhammer pipeline schema` (offline) |
| The docs site | `/schema/pipeline-v1.json` |

## Editor completion

YAML with the YAML language server (VS Code YAML extension and others), as the first line of the file:

```yaml
# yaml-language-server: $schema=https://clawhammer.dev/schema/pipeline-v1.json
```

TOML with Taplo (Even Better TOML):

```toml
#:schema https://clawhammer.dev/schema/pipeline-v1.json
```

Self-hosted? Point either comment at `https://your-server/api/v1/schema/pipeline.json` instead.

The schema checks shape (keys, types, enums, required keys); it cannot check what only the validator knows, such as `needs` cycles, expression contexts or cron frequency. Run `clawhammer pipeline validate` for the full check. Every key and type is listed in the [Syntax reference](/pipelines/syntax-reference/).
