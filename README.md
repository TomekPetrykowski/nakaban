# nabakan

[![CI](https://github.com/TomekPetrykowski/nabakan/actions/workflows/ci.yml/badge.svg)](https://github.com/TomekPetrykowski/nabakan/actions/workflows/ci.yml)

A small, self-hosted kanban board shared by an AI coding agent and you. The agent plans and
reports its work through MCP; you follow along in the browser, approve what it may work on and
review the results the way you review a pull request.

- **Five fixed columns:** backlog → todo → in-progress → accepting → finished.
- **You stay in control:** the agent proposes cards into the backlog and works only on what you
  moved to todo. Only you accept finished work.
- **GitHub-style review:** Comment, Request changes or Accept. Every comment is a thread the agent
  answers; only you resolve threads, and Accept waits until all are resolved.
- **Questions on any card:** the agent asks about a card it proposed, you answer in a thread on
  the board, and you can ask the agent the same way.
- **"Waiting for you":** when the agent asks something in the terminal, its card lights up and
  you get a notification.
- **Images everywhere:** paste screenshots and mocks into cards and reviews; the agent sees them.
- **Sprints, live updates, keyboard navigation (press `?`), a snapshot in your repository**
  (`.nabakan/`), and Claude Code skills for the whole workflow.

One Go binary with the web UI built in, SQLite for storage. No accounts or authentication:
**run it on a private network** (home LAN, VPN, Tailscale).

## Run it

> nabakan has **no login**. Anyone who can reach the port can read and change every board.
> Run it on a private network, or behind a reverse proxy that adds authentication.

### Docker

```sh
docker run -d --name nabakan -p 8080:8080 -v nabakan-data:/data ghcr.io/tomekpetrykowski/nabakan:latest
```

Open http://localhost:8080 (or `http://<server>:8080`). Data lives in the `nabakan-data`
volume. Images are published for `linux/amd64` and `linux/arm64`; `latest` is the newest
release, `edge` follows the main branch.

With compose, use [`compose.yaml`](compose.yaml) from this repository:

```sh
docker compose up -d
```

To build the image from a checkout instead:

```sh
docker build -t nabakan .
docker run -d --name nabakan -p 8080:8080 -v nabakan-data:/data nabakan
```

### Binary

Needs Go 1.26+ and Node 22+.

```sh
make build
NABAKAN_DATA_DIR=./data bin/nabakan
```

## Connect an agent

Create a board per repository in the UI. Its settings show the command to run in that
repository; for Claude Code:

```sh
claude mcp add --transport http nabakan http://<server>:8080/mcp/b/<board>
```

or commit a `.mcp.json`:

```json
{ "mcpServers": { "nabakan": { "type": "http", "url": "http://<server>:8080/mcp/b/<board>" } } }
```

The server explains the workflow to the agent when it connects, so no extra prompt is needed.
Try: *"Look at the nabakan board and propose cards for what we discussed."*

The agent gets tools to read the board (`board_overview`, `list_cards`, `get_card`,
`next_card`), to work (`create_card`, `start_card`, `checklist_add`, `checklist_update`,
`attach_image`, `submit_for_review`, …), to answer reviews (`take_back_for_changes`,
`reply_to_thread`), to ask you about a card (`ask_question`), to flag that it waits for you (`request_attention`) and to export the board
(`export_board`). Rules it may not break (approving its own work, resolving your comments) come
back as errors that tell it what to do instead.

### Skills for the agent

The repository is also a Claude Code plugin marketplace. Its `nabakan` plugin adds skills that
walk the agent through the board's workflow:

```
/plugin install nabakan --marketplace TomekPetrykowski/nabakan
```

(On older Claude Code: `/plugin marketplace add TomekPetrykowski/nabakan`, then
`/plugin install nabakan@nabakan`.)

| Skill | What it does |
|---|---|
| `/nabakan:plan` | turns a goal into backlog cards with descriptions and checklists, asking questions on cards where a decision is yours |
| `/nabakan:work` | takes the next approved card (or the one you name), keeps its checklist current and submits it for review |
| `/nabakan:address-review` | takes a reviewed card back, fixes each comment, replies in the threads and submits again |
| `/nabakan:export` | writes the `.nabakan/` snapshot into the repository |

The agent also picks them up on its own when your request matches. The skills use the board's
MCP tools, so connect the board first (above).

### Flag cards automatically with hooks

So you do not depend on the agent remembering `request_attention`, add the Claude Code hooks
from **Board settings → Flag cards automatically with Claude Code hooks** to the repository's
`.claude/settings.json`. Whenever Claude Code waits for you, the card in progress gets the
"waiting for you" flag; when you reply, it goes away.

## HTTPS and browser notifications

Browsers show system notifications only on HTTPS or `localhost`. Put nabakan behind the reverse
proxy you already run and terminate TLS there. Two things matter: Server-Sent Events
(`/api/events`) must not be buffered, and requests should keep their `Host` header (it is used
for image links in exports; or set `NABAKAN_PUBLIC_URL`). For Caddy:

```
kanban.example.lan {
	reverse_proxy nabakan:8080 {
		flush_interval -1
	}
}
```

Then turn on notifications in the UI's settings menu.

## Snapshot in the repository

The board stays the source of truth; a snapshot puts readable markdown next to your code:

```
.nabakan/<board>/README.md                       sprint and cards per column
.nabakan/<board>/<status>/AK-12-login-page.md    one file per card: front matter, description,
                                                 checklist, review threads
.nabakan/<board>/assets/                         images (zip and CLI only)
```

Three ways to make one; the output only changes when the board does:

- ask the agent ("export the board"), which uses `export_board`; images stay links to the
  server;
- **Board settings → Download snapshot**, a zip to unpack in the repository root;
- on the server: `nabakan export -board <board> -out /path/to/repo`.

## Configuration

| Variable | Default | |
|---|---|---|
| `NABAKAN_ADDR` | `:8080` | listen address |
| `NABAKAN_DATA_DIR` | `data` (`/data` in Docker) | database and images |
| `NABAKAN_PUBLIC_URL` | from each request | base URL for image links in exports, e.g. `https://kanban.lan` |
| `NABAKAN_MAX_UPLOAD_MB` | `10` | largest image upload |
| `NABAKAN_DEBUG` | | set to log every API request |

## Backups

Everything is in the data directory: `nabakan.db` (SQLite) and `attachments/`. Stop the
container and archive the volume:

```sh
docker compose stop nabakan
docker run --rm -v nabakan_nabakan-data:/data -v "$PWD":/backup alpine tar czf /backup/nabakan.tgz -C /data .
docker compose start nabakan
```

(The volume name starts with the compose project name, usually the folder name; see
`docker volume ls`.) Without stopping, `sqlite3 nabakan.db ".backup backup.db"` takes a
consistent copy of the database.

## Development

```sh
make dev     # Go server on :8080 with the Vite dev server (hot reload)
make test    # go vet, go test, svelte-check
make build   # production UI + bin/nabakan
```

How the code is organised, the domain rules and the working conventions are in
[AGENTS.md](AGENTS.md); the full design is in [docs/PLAN.md](docs/PLAN.md).
