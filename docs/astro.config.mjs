import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

export default defineConfig({
  integrations: [
    starlight({
      title: 'clawhammer',
      sidebar: [
        { label: 'Getting started', items: [{ label: 'Introduction', slug: 'getting-started/introduction' }, { label: 'Install', slug: 'getting-started/install' }, { label: 'Quickstart (5 minutes)', slug: 'getting-started/quickstart-5-minutes' }, { label: 'Concepts & vocabulary', slug: 'getting-started/concepts-vocabulary' }] },
        { label: 'Guides', items: [{ label: 'Repositories', slug: 'guides/repositories' }, { label: 'Organizations, Teams and access', slug: 'guides/organizations-teams' }, { label: 'Personal Access Tokens', slug: 'guides/personal-access-tokens' }, { label: 'Git over SSH', slug: 'guides/ssh-access' }, { label: 'Issues and search', slug: 'guides/issues' }, { label: 'Pull Requests and merging', slug: 'guides/pull-requests' }, { label: 'Code review', slug: 'guides/code-review' }, { label: 'Protection rules', slug: 'guides/protection-rules' }, { label: 'Releases', slug: 'guides/releases' }, { label: 'Migrate from GitHub/Gitea/Forgejo', slug: 'guides/migrate-from-github-gitea-forgejo' }, { label: 'Mirrors', slug: 'guides/mirrors' }] },
        { label: 'Pipelines', items: [{ label: 'Your first Pipeline', slug: 'pipelines/your-first-pipeline' }, { label: 'Syntax reference', slug: 'pipelines/syntax-reference' }, { label: 'Triggers', slug: 'pipelines/triggers' }, { label: 'Expressions', slug: 'pipelines/expressions' }, { label: 'Matrix', slug: 'pipelines/matrix' }, { label: 'Services', slug: 'pipelines/services' }, { label: 'Caching', slug: 'pipelines/caching' }, { label: 'Artifacts', slug: 'pipelines/artifacts' }, { label: 'Structured failures', slug: 'pipelines/structured-failures' }, { label: 'Secrets & Variables', slug: 'pipelines/secrets-variables' }, { label: 'Runners', slug: 'pipelines/runners' }, { label: 'Sandboxes', slug: 'pipelines/sandboxes' }] },
        { label: 'Agents', items: [{ label: 'Overview', slug: 'agents/overview' }, { label: 'Agent Principals & Sponsors', slug: 'agents/agent-principals-sponsors' }, { label: 'Autonomy Policies', slug: 'agents/autonomy-policies' }, { label: 'Leases', slug: 'agents/leases' }, { label: 'Plans', slug: 'agents/plans' }, { label: 'Trajectories', slug: 'agents/trajectories' }, { label: 'Quotas & runaway guard', slug: 'agents/quotas-runaway-guard' }, { label: 'Connecting Claude Code / Codex / Cursor', slug: 'agents/connecting-claude-code-codex-cursor' }] },
        { label: 'Reference', items: [{ label: 'CLI', slug: 'reference/cli' }, { label: 'REST API', slug: 'reference/rest-api' }, { label: 'MCP tools', slug: 'reference/mcp-tools' }, { label: 'Events & Webhooks', slug: 'reference/events-webhooks' }, { label: 'Configuration', slug: 'reference/configuration' }, { label: 'Pipeline JSON Schema', slug: 'reference/pipeline-json-schema' }, { label: 'Error rule codes', slug: 'reference/error-rule-codes' }] },
        { label: 'Operations', items: [{ label: 'Deploy on a VPS', slug: 'operations/deploy-on-a-vps' }, { label: 'Docker', slug: 'operations/docker' }, { label: 'Postgres', slug: 'operations/postgres' }, { label: 'Backup & restore', slug: 'operations/backup-restore' }, { label: 'Metrics', slug: 'operations/metrics' }, { label: 'Security hardening', slug: 'operations/security-hardening' }, { label: 'Upgrading', slug: 'operations/upgrading' }] },
      ],
    }),
  ],
});
