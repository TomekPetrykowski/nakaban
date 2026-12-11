# AGENTS.md

> **Rule #0:** Whenever the user states a new rule, convention or preference during work,
> add it to [User rules](#user-rules) below (with date and a short "why"), and update any
> conflicting point elsewhere in this file instead of duplicating it.

## About the project

**nākaban** (ASCII `nakaban`) is a simple, self-hosted kanban board that bridges an AI agent and a human:
the agent structures its work through MCP, the human monitors progress in the browser
and reviews results (GitHub-style review: Comment / Request changes / Accept).

This file is the reference for scope, rules and conventions; the code is the reference for the
data model and API. User-facing docs: `README.md` (short) and `docs/GUIDE.md` (everything else).

### Stack

- **Backend:** Go 1.26+ (`modernc.org/sqlite` requires it), stdlib `net/http` (`ServeMux` patterns), `log/slog`,
  SQLite via `modernc.org/sqlite` (pure Go, no CGO), `database/sql`,
  MCP via `github.com/modelcontextprotocol/go-sdk` (Streamable HTTP).
- **Frontend:** Svelte 5 (runes) + Vite, SPA, built to `web/dist` and embedded with `go:embed`.
- **CSS:** plain modern CSS, no frameworks or preprocessors. Font: JetBrains Mono (variable,
  SIL OFL), self-hosted from `web/src/assets/fonts/` (`styles/fonts.css`), no CDN.
- **Live updates:** Server-Sent Events.
- **Deployment:** a single binary in a distroless Docker image, data in the `/data` volume.
  No auth, because the app runs behind a VPN on a private network.

## Domain rules (source of truth, do not break)

Five fixed states: `backlog`, `todo`, `in-progress`, `accepting`, `finished`.

| Transition | Agent | User |
|---|---|---|
| create card | yes, always into `backlog` | yes, any state |
| backlog → todo ("approved, you may take it") | **no** | yes |
| todo → in-progress | yes | yes |
| in-progress → todo | yes | yes |
| in-progress → accepting | yes, with a summary | yes |
| accepting → finished (Accept) | **never** | yes, only with no open threads (review comments or questions) |
| accepting → in-progress | yes, **only when the card has open review threads** | yes (Request changes, requires ≥1 comment) |
| any other move | no | yes |

- The agent takes work only from `todo`.
- Threads come in two kinds. **Review comments**: each comment in a review starts a thread.
  **Comments**: either side may start a thread outside the review on a card in any state but
  `finished` (agent: `add_comment`, e.g. on a card it proposed in the backlog). The other side
  replies in the thread. Only open _review_ threads let the agent take a card back from
  `accepting`; an agent question waiting for the user counts as "needs you".
- **Only the user** resolves threads. A resolved thread cannot be reopened; a new remark
  means a new thread.
- Accept is blocked while any thread is open (review comment or question).
- Attention flag ("agent waiting for you in CLI"): set by the agent and cleared by the
  agent's next mutation of that card, by `clear_attention`, or by the user's Dismiss.
- **Sprints:** a board may have at most one active sprint. The backlog is shared by the
  whole board; other columns show the active sprint. A card joins the active sprint when it
  leaves the backlog and drops its sprint when it returns there. Only the user starts, edits
  and closes sprints. Closing one moves each unfinished card to the next sprint (status
  kept) or to the backlog, as the user chooses; finished cards stay in the closed sprint.
  The agent reads the active sprint and its goal but never changes sprints.
- All transition rules live **only** in `internal/workflow`. Other layers call it and
  never re-implement the checks.

## Architecture

```
cmd/nakaban        entrypoint (serve, export, healthcheck)
internal/config    env config (NAKABAN_ADDR, NAKABAN_DATA_DIR, NAKABAN_PUBLIC_URL, NAKABAN_MAX_UPLOAD_MB)
internal/store     SQLite, embedded migrations, repositories
internal/workflow  state machine + actor rules (pure, table-tested)
internal/service   domain operations; every mutation emits an event
internal/events    pub/sub hub for SSE
internal/api       REST + SSE + /files (thin layer, actor=user)
internal/mcpserver MCP tools (thin layer, actor=agent), endpoint /mcp/b/{slug}, stateless
internal/export    .nakaban/ markdown snapshot + zip
web/               Svelte app
claude-plugin/     Claude Code plugin with skills (plan, work, address-review, export);
                   listed by .claude-plugin/marketplace.json at the repo root
```

- REST and MCP are thin adapters over `service`, and the actor (`user` / `agent`) is
  always passed explicitly.
- Workflow violations surface as clear errors (MCP: `isError` tool results that explain
  what the agent should do instead).
- The skills in `claude-plugin/skills/` describe the workflow in terms of the MCP tools: when a
  tool or rule changes, update them and the server `instructions` together. Bump
  `claude-plugin/.claude-plugin/plugin.json` `version` when a skill changes, and check with
  `claude plugin validate .`.
- MCP tools answer in compact plain text with every id the agent needs next (card refs,
  checklist item ids, thread ids). Every tool checks that the card belongs to the board in
  the URL. The server `instructions` in `internal/mcpserver/server.go` teach the agent the
  workflow; keep them in sync with the rules above.

## Working style

- Communicate with the user in **Polish**. Code, comments, commit messages and UI text
  are in **English**.
- Work in small steps. Each step ends with a working build and passing tests.
- Changing a workflow rule requires updating the table-driven test **and** this file in
  the same step.
- Ask the user before adding any new dependency (Go module or npm package).
- CSS: `@layer`, native nesting, custom properties, `color-scheme` + `light-dark()`,
  `oklch()`, `:has()`, container queries, `<dialog>`/`popover`. Light and dark themes
  follow the system, with a manual toggle.
- Prefer the stdlib and small amounts of own code over libraries.
- Frontend code is formatted with the project's Prettier (`web/.prettierrc`: no semicolons,
  single quotes, width 160, `prettier-plugin-svelte`). Editors must use the Prettier from
  `web/node_modules`; a mismatched one leaves `<style ✂prettier:content✂="…">` (base64) in
  `.svelte` files and the styles vanish.
- Before finishing a task, run `go vet ./...`, `go test ./...`, `npm run check`
  (svelte-check) and `npm run build` in `web/`.

## Commands

Frontend only (`npm run dev` proxies `/api`, `/files` and `/mcp` to a Go server on :8080):

```
cd web
npm run dev              # Vite dev server with HMR
npm run check            # svelte-check
npm run build            # production build to web/dist
npm run format           # Prettier (web/.prettierrc, with prettier-plugin-svelte)
```

Backend and whole app:

```
make dev                 # Go server on :8080 (proxies the UI to Vite) + Vite dev server (HMR)
make test                # go vet + go test ./... + svelte-check
make build               # web build + bin/nakaban with the embedded frontend
make docker              # docker build -t nakaban .
```

- `web/dist` must exist for `go build` (`go:embed`); `make` creates a placeholder if needed.
- `nakaban export -board SLUG -out DIR` writes the `.nakaban/` snapshot (works while the server
  runs). Export output must stay deterministic (no export timestamps); its format is pinned by
  `internal/export/testdata/board.golden` (`go test ./internal/export -update` after an
  intended change).
- Deployment: the project ships the app image (`Dockerfile`, `ghcr.io/<owner>/nakaban` for
  amd64 and arm64), release binaries (linux/darwin amd64+arm64, windows amd64) and a
  one-service `compose.yaml`; HTTPS comes from the user's own reverse proxy. CI
  (`.github/workflows/ci.yml`) runs gofmt, vet, tests, svelte-check and the web build. The
  image runs as distroless `nonroot`, so `/data` is owned by 65532.
- Releases are automatic (`.github/workflows/release.yml`): every push to main that touches
  `cmd/`, `internal/`, `web/`, `go.mod`, `go.sum`, `Dockerfile` or `.dockerignore` runs CI,
  builds the image (`X.Y.Z`, `X.Y`, `latest`, `edge`, via the reusable `docker.yml`) and the
  binaries, then creates the tag `vX.Y.Z` and a GitHub release whose notes are the commits since
  the previous tag. The version is `VERSION` when it is higher than the last tag, otherwise the
  last tag's patch + 1. Bump `VERSION` by hand for a minor or major release; never create
  release tags by hand. The workflow creates the tag itself and calls `docker.yml` directly,
  because a tag pushed by a workflow does not start other workflows.
- Server env: `NAKABAN_ADDR` (`:8080`), `NAKABAN_DATA_DIR` (`data`), `NAKABAN_PUBLIC_URL`,
  `NAKABAN_MAX_UPLOAD_MB` (10), `NAKABAN_DEV_PROXY` (dev only), `NAKABAN_DEBUG` (request log).
- REST errors are JSON `{"error": "..."}`: 400 invalid input, 404 not found, 409 conflict,
  422 workflow rule. SSE (`GET /api/events[?board=slug]`) sends `event: change` with
  `{type, actor, board, at, payload}` and replays from `Last-Event-ID`.

### Frontend notes

- Routing is hash-based (`#/`, `#/b/<slug>`, `#/b/<slug>/c/<card-id>`), so the Go server
  needs no SPA fallback rules.
- `web/src/lib/store.svelte.js` is the single client state, loaded over REST (`lib/api.js`)
  and patched by the SSE stream. Mutations apply locally first, then take the server's card;
  a refusal shows the server's message in a toast and reloads the board. The client mirrors
  sprint placement only for instant feedback; the server decides.
- Notifications (bell) are stored by the server, only for agent actions (proposed card,
  ready for review, taken back, reply, waiting in the CLI), and arrive as
  `notification.created` events; the client toasts the ones that need the user now.
- Claude Code hooks call `POST/DELETE /api/boards/{slug}/attention`; the server flags the most
  recently changed in-progress card. Hook commands must discard output and never fail
  (`>/dev/null 2>&1 || true`): `UserPromptSubmit` output would reach Claude's context.
- An open card is shown in a split view next to the board, never as an overlay on desktop.
  Clicking another card swaps the panel's content.
- What needs the user is shown by colour on the cards and in the notifications panel (bell).
  There is no separate "needs you" strip.
- Menus are `Menu.svelte` (a modal `<dialog>` with a transparent backdrop), so a click outside
  only closes the menu. Do not use `popover` for menus. Buttons inside forms that do not
  submit must have `type="button"`.
- Visual rules: boxes (cards, controls, panels) use `border: var(--border) solid …` plus the
  single `--shadow-card`; weights come from `--weight-regular|medium|strong`, never raw numbers.
  Colours come only from the tokens in `styles/tokens.css`: Catppuccin Latte (light, darker
  text) and Mocha (dark). Columns are framed panels with the lowercase title set into the top
  edge and the count as `[n]`; each state has a `--status-*` colour for the column title and
  the card id (`#HL-3`). Corners are almost square (3px). "Needs you" is yellow, the agent is
  mauve. The open card is a grey fill, the keyboard focus is a blue ring: never the same
  mark. Review threads: open is yellow, "the agent replied" grey, resolved green; the review
  box has no tint. The base size is 17px (`html { font-size: 106.25% }`); size in rem.
- Wide content must never widen its container: grids that hold markdown or code use
  `grid-template-columns: minmax(0, 1fr)`, and markdown code blocks have `contain: inline-size`.
- Keyboard: arrows move between cards (`lib/keys.js`), Enter opens, Esc closes the panel,
  Ctrl/Cmd+Enter submits any `MarkdownEditor` (its `onsubmit`, or else the surrounding form),
  `?` lists the shortcuts (`ShortcutsDialog.svelte`); keep that list in sync.

## User rules

<!-- Append new rules here: - YYYY-MM-DD: rule — why -->

- 2026-12-06: The agent may move a card from `accepting` back to `in-progress` itself, but
  only when the card has open review comments. Why: the user leaves review comments, then
  tells the agent in the CLI to fix them, and the agent moves the card on its own.
- 2026-12-06: The card opens in a split view beside the board; selecting another card swaps
  its content. Why: the user wants to keep the board visible while reading a card.
- 2026-12-06: No "needs you" strip. Mark cards that need the user with colour, and list events
  in a notifications panel behind a bell icon; clicking a notification opens the card. Why:
  the strip felt noisy.
- 2026-12-06: Columns carry a faint tint of their state colour; column titles are small.
  Prefer lighter weights and softer colours overall. Why: the first mock felt heavy.
- 2026-12-06: A click outside a menu must never reach the board underneath. Why: clicking
  the blurred area opened a card by accident.
- 2026-12-06: Boards are split into sprints (named stage, shared backlog, user chooses where
  unfinished cards go on close, agent read-only). Why: keep one board from piling up cards.
- 2026-12-06: Vertical space on the board is precious: sprint details live in a dropdown next
  to the board name, not in a bar above the columns. Why: the bar took height the columns need.
- 2026-12-06: Text on the board list wraps instead of being cut off (clamp very long text and
  show the full text on hover); secondary info like "Updated …" goes into a corner. Why: the
  sprint goal was truncated and the timestamp took horizontal space.
- 2026-12-06: Keep this file updated with every new rule the user gives. Why: it is the
  shared memory of working style and rules for all agents on this project.
- 2026-12-08: Ship only the Docker image of the app; no bundled Caddy or other proxy. Why: the
  user already runs Caddy in their homelab and terminates HTTPS there.
- 2026-12-08: The project is called **nabakan** (an anagram of akanban). Old names keep working
  where users depend on them (`AKANBAN_*` env vars, `akanban.db` renamed on start, saved UI
  settings). Why: a new name before the public release.
- 2026-12-08: Released on GitHub with CI and a published Docker image (GHCR). Why: anyone should
  be able to pull the image and run it locally.
- 2026-12-09: Look "V2": JetBrains Mono everywhere, Catppuccin Mocha (dark) and Latte (light)
  with higher contrast, 2px borders, a 17px base size, framed columns with the title in the
  frame, coloured `#` card ids, no highlighted accepting counter, a calm accepting status (no
  loud fill), and a logo of three equal bars (blue, yellow, green). Why: at 100% zoom the UI
  felt small, thin and low-contrast; the user wants a slightly "hacker" character without a
  TUI, usable as an everyday kanban, not only a review queue.
- 2026-12-08: Comments outside the review: the agent asks on any card (backlog included) and
  the user answers there, or the user asks the agent. Why: the agent raised comments on backlog
  cards and the user had no way to answer them on the board.
- 2026-12-09: The project is called **nākaban**: that spelling (with the macron) in the logo, the
  top bar, the page title, README and UI prose; ASCII **nakaban** everywhere else (binary, Go
  module, image, env `NAKABAN_*`, MCP server, plugin, `.nakaban/`). Both earlier names keep
  working (`NABAKAN_*`/`AKANBAN_*` env vars, `nabakan.db`/`akanban.db` renamed on start, saved UI
  settings). Why: it reads better and sounds like "na kanbanie" (Polish: "on the kanban").
- 2026-12-09: The README stays short and calm (logo, description, philosophy after Toyota's six
  kanban rules, install, connecting an agent, license); everything else lives in
  `docs/GUIDE.md`. Why: the README should feel like kanban itself: order, calm, nothing extra.
- 2026-12-09: Logo bars are 1.5× wider (7.5 wide, 2.5 apart, 18 high) in fixed colours
  `#8caaee`, `#e5c890`, `#a6d189` in both themes (`--logo-*`, favicons). The README logo
  (`docs/logo.svg`) sets `nākaban` in slanted JetBrains Mono; the UI keeps it upright. Why: the
  user's chosen look for the brand.
- 2026-12-09: `docs/PLAN.md` was removed; it had served its purpose. Why: the app is built, and
  AGENTS.md, the code and `docs/GUIDE.md` now carry what it held.
- 2026-12-09: Releases happen on their own: a push to main that changes code or the image gets
  the next version (patch bump, or `VERSION` when bumped by hand), a Docker image, binaries for
  Linux, macOS and Windows, and a GitHub release listing the commits. Why: the user does not
  want to tag and publish by hand.
- 2026-12-11: Prettier with `prettier-plugin-svelte` is a dev dependency of `web/`, configured in
  `web/.prettierrc`; Zed formats `.svelte` files whole (`.zed/settings.json`). Why: the user edits
  in Zed with `format_on_save: "modifications"`, and range formatting broke `<style>` blocks in
  `.svelte` files (left the content base64-encoded).
