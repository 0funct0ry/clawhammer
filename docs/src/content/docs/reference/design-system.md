---
title: Design system
---

The web UI is built from in-house, shadcn-style components (no Radix, no component package). Everything lives in `web/src/components/ui/`, one component per file with a doc comment and a Vitest test. The approved design is `internal-docs/MOCKUP.html`; the screens match it, and every later milestone builds its screens the same way.

![Dashboard, light, 1440 px](../../../assets/ui/dashboard-light-1440.png)
![Pull Request files, dark, 1440 px](../../../assets/ui/pull-files-dark-1440.png)

## Tokens and theme

`web/src/styles/tokens.css` holds the semantic tokens exactly as in the approved mockup: `--background`, `--foreground`, `--card`, `--popover`, `--primary`, `--secondary`, `--muted`, `--accent`, `--destructive`, `--border`, `--input`, `--ring`, plus `--success`, `--warning`, `--info`, `--agent` and `--lease` (each with a `-soft` variant). `--primary`, `--success`, `--destructive` and `--agent` also have a `-foreground` token for text on a filled background (white in light mode, the dark surface colour in dark mode); `--subtle` is the quietest text colour. `theme-map.css` exposes them to Tailwind (`bg-background`, `text-muted-foreground`, `border-border`, `ring-ring`).

The theme is system, light or dark. Until Settings › Appearance exists it is stored in the browser (`localStorage`); "system" follows `prefers-color-scheme`.

Fonts (Manrope, Geist Mono) are self-hosted from `/fonts`; the UI makes no third-party requests and needs no CSP change. Licences are in `web/THIRD-PARTY-NOTICES.md`.

## Contrast

Every foreground/background pair the UI renders must meet WCAG 2.2 AA in the light, dark and system-dark token blocks: 4.5:1 for text and 3:1 for the focus ring and control borders. `pnpm -C web contrast` (also `make web-contrast`, a Vitest test and a CI step) parses `tokens.css` and fails on any pair below the line. When you add a token pair, add it to `PAIRS` in `web/scripts/contrast.ts`. The M10.7 pass darkened some mockup colours to meet the line (primary `#5D55EF`, success `#177E47`, warning `#A16100`, info `#046AD2`, destructive `#D6193E`, lease `#AC521D`, subtle `#636E7C`, control border `#8492A5`-range) and made text on a filled primary button dark in dark mode.

User-chosen colours (Issue labels) never set text colour directly: the label text is the label colour mixed toward the foreground (`.lbl`), so any colour stays readable in both themes.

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

## Testing the design

The conformance suites live in `web/conformance/` and run against the built binary on their own data dir, seeded with the northwind / atlas-api dataset (`pnpm -C web conformance`, or `make e2e`):

- **Visual regression**: every screen of the mockup's "All screens" list (`conformance/routes.ts`) in light and dark at 375, 768 and 1440 px, with the clock frozen. Baselines are committed under `conformance/__screenshots__/`; CI fails above a 2 % pixel diff. Regenerate them with `make e2e-update` on the platform CI uses, because font rendering differs between macOS and Linux.
- **Accessibility**: axe (WCAG 2.2 A/AA) on every route in both themes, zero serious or critical violations, plus keyboard-only walkthroughs (palette, `?` sheet, `g` jumps, list navigation, dialog focus trap, visible focus rings).
- **Performance**: Largest Contentful Paint under 1.5 s on the Repository page at 4× CPU throttling, fonts preloaded, CodeMirror absent from the initial load.

## Gallery and budgets

`/-/components` shows every component in light and dark side by side. It is available in dev builds and to site administrators. `pnpm -C web size` (run by CI and `make web-size`) enforces the initial JS budget of 180 KB gzip and a budget for the lazy CodeMirror chunk.
