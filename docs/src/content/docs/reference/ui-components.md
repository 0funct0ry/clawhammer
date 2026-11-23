---
title: UI components
---

The web UI is built from in-house, shadcn-style components (no Radix, no component package). Everything lives in `web/src/components/ui/`, one component per file with a doc comment and a Vitest test.

## Tokens and theme

`web/src/styles/tokens.css` holds the semantic tokens exactly as in the approved mockup: `--background`, `--foreground`, `--card`, `--popover`, `--primary`, `--secondary`, `--muted`, `--accent`, `--destructive`, `--border`, `--input`, `--ring`, plus `--success`, `--warning`, `--info`, `--agent` and `--lease` (each with a `-soft` variant). `theme-map.css` exposes them to Tailwind (`bg-background`, `text-muted-foreground`, `border-border`, `ring-ring`).

The theme is system, light or dark. Until Settings › Appearance exists it is stored in the browser (`localStorage`); "system" follows `prefers-color-scheme`.

Fonts (Manrope, Geist Mono) are self-hosted from `/fonts`; the UI makes no third-party requests and needs no CSP change. Licences are in `web/THIRD-PARTY-NOTICES.md`.

## Components

| Group | Components |
|---|---|
| Actions | Button (9 variants, 5 sizes, loading), ButtonGroup |
| Labels and status | Badge (9 variants), Label, Kbd, StatusIcon, StateBadge |
| Layout | Card, CardHeader, CardTitle, CardDescription, CardAction, CardContent, CardFooter, ListItem |
| Forms | Input, InputGroup, Textarea, Checkbox, RadioGroup, RadioCard, Switch, Select, Combobox, Segmented, Field |
| Navigation and data | Tabs, Table, Pagination |
| People and feedback | Avatar (user, agent, org), AvatarStack, Alert, Progress, Separator, Skeleton, EmptyState |
| Overlays | DropdownMenu, Popover, Tooltip, Dialog (with typed-name confirm), Sheet, ToastStack, CommandPalette |

`Select`, `Combobox` and the menus are popovers, never a native `<select>`; dialogs are never the native `<dialog>`. All popovers share `useDismiss` (Esc, outside click) and modal ones `useFocusTrap`.

## Editors

- **MarkdownEditor** (`components/MarkdownEditor.tsx`): Write/Preview tabs, formatting toolbar, `@` and `#` completion, "Insert suggestion" when `suggest` is set, a footer with an actions slot, ⌘/Ctrl+Enter to submit, and `onFiles` for paste/drop uploads.
- **CodeEditor** (`ui/CodeEditor.tsx`): CodeMirror 6 in its own lazy chunk (ADR 0005), with Go, YAML, TOML, Markdown, JSON, CODEOWNERS and shell modes, Tab/Shift-Tab indentation, a status bar and an optional `validate(text) → {line, msg}` hook that marks the gutter and shows ✓/✗. Pages that only display code use `CodeView`, which never loads the editor chunk.

## Gallery and budgets

`/-/components` shows every component in light and dark side by side. It is available in dev builds and to site administrators. `pnpm -C web size` (run by CI and `make web-size`) enforces the initial JS budget of 180 KB gzip and a budget for the lazy CodeMirror chunk.
