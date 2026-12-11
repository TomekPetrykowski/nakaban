# nākaban guide

Everything the [README](../README.md) leaves out: what the board does, how the agent connects,
and how to run it well.

## What it does

- **Five fixed columns:** backlog → todo → in-progress → accepting → finished.
- **You stay in control:** the agent proposes cards into the backlog and works only on what you
  moved to todo. Only you accept finished work.
- **GitHub-style review:** Comment, Request changes or Accept. Every comment is a thread the agent
  answers; only you resolve threads, and Accept waits until all are resolved.
- **Comments on any card:** the agent asks about a card it proposed, you answer in a thread on
  the board, and you can ask the agent the same way.
- **"Waiting for you":** when the agent asks something in the terminal, its card lights up and
  you get a notification.
- **Images everywhere:** paste screenshots and mocks into cards and reviews; the agent sees them.
- **Sprints, live updates, keyboard navigation (press `?`), a snapshot in your repository**
  (`.nakaban/`), and Claude Code skills for the whole workflow.

One Go binary with the web UI built in, SQLite for storage.

> nākaban has **no login**. Anyone who can reach the port can read and change every board.
> Run it on a private network, or behind a reverse proxy that adds authentication.

## Connect an agent

Create a board per repository in the UI. Its settings show the command to run in that
repository; for Claude Code:

```sh
claude mcp add --transport http nakaban http://<server>:8080/mcp/b/<board>
```

or commit a `.mcp.json`:

```json
{
  "mcpServers": {
    "nakaban": { "type": "http", "url": "http://<server>:8080/mcp/b/<board>" }
  }
}
```

The server explains the workflow to the agent when it connects, so no extra prompt is needed.
Try: _"Look at the nakaban board and propose cards for what we discussed."_

The agent gets tools to read the board (`board_overview`, `list_cards`, `get_card`,
`next_card`), to work (`create_card`, `start_card`, `checklist_add`, `checklist_update`,
`attach_image`, `submit_for_review`, …), to answer reviews (`take_back_for_changes`,
`reply_to_thread`), to ask you about a card (`add_comment`), to flag that it waits for you (`request_attention`) and to export the board
(`export_board`). Rules it may not break (approving its own work, resolving your comments) come
back as errors that tell it what to do instead.

### Skills for the agent

The repository is also a Claude Code plugin marketplace. Its `nakaban` plugin adds skills that
walk the agent through the board's workflow:

```
/plugin install nakaban --marketplace TomekPetrykowski/nakaban
```

(On older Claude Code: `/plugin marketplace add TomekPetrykowski/nakaban`, then
`/plugin install nakaban@nakaban`.)

| Skill | What it does |
|---|---|
| `/nakaban:plan` | turns a goal into backlog cards with descriptions and checklists, asking questions on cards where a decision is yours |
| `/nakaban:work` | takes the next approved card (or the one you name), keeps its checklist current and submits it for review |
| `/nakaban:address-review` | takes a reviewed card back, fixes each comment, replies in the threads and submits again |
| `/nakaban:export` | writes the `.nakaban/` snapshot into the repository |

The agent also picks them up on its own when your request matches. The skills use the board's
MCP tools, so connect the board first (above).

### Flag cards automatically with hooks

So you do not depend on the agent remembering `request_attention`, add the Claude Code hooks
from **Board settings → Flag cards automatically with Claude Code hooks** to the repository's
`.claude/settings.json`. Whenever Claude Code waits for you, the card in progress gets the
"waiting for you" flag; when you reply, it goes away.

## HTTPS and browser notifications

Browsers show system notifications only on HTTPS or `localhost`. Put nākaban behind the reverse
proxy you already run and terminate TLS there. Two things matter: Server-Sent Events
(`/api/events`) must not be buffered, and requests should keep their `Host` header (it is used
for image links in exports; or set `NAKABAN_PUBLIC_URL`). For Caddy:

```
kanban.example.lan {
	reverse_proxy nakaban:8080 {
		flush_interval -1
	}
}
```

Then turn on notifications in the UI's settings menu.

## Snapshot in the repository

The board stays the source of truth; a snapshot puts readable markdown next to your code:

```
.nakaban/<board>/README.md                       sprint and cards per column
.nakaban/<board>/<status>/AK-12-login-page.md    one file per card: front matter, description,
                                                 checklist, review threads
.nakaban/<board>/assets/                         images (zip and CLI only)
```

Three ways to make one; the output only changes when the board does:

- ask the agent ("export the board"), which uses `export_board`; images stay links to the
  server;
- **Board settings → Download snapshot**, a zip to unpack in the repository root;
- on the server: `nakaban export -board <board> -out /path/to/repo`.

## Configuration

| Variable | Default | |
|---|---|---|
| `NAKABAN_ADDR` | `:8080` | listen address |
| `NAKABAN_DATA_DIR` | `data` (`/data` in Docker) | database and images |
| `NAKABAN_PUBLIC_URL` | from each request | base URL for image links in exports, e.g. `https://kanban.lan` |
| `NAKABAN_MAX_UPLOAD_MB` | `10` | largest image upload |
| `NAKABAN_DEBUG` | | set to log every API request |

## Backups

Everything is in the data directory: `nakaban.db` (SQLite) and `attachments/`. Stop the
container and archive the volume:

```sh
docker compose stop nakaban
docker run --rm -v nakaban_nakaban-data:/data -v "$PWD":/backup alpine tar czf /backup/nakaban.tgz -C /data .
docker compose start nakaban
```

(The volume name starts with the compose project name, usually the folder name; see
`docker volume ls`.) Without stopping, `sqlite3 nakaban.db ".backup backup.db"` takes a
consistent copy of the database.

## Migrating from nabakan

The project was called **nabakan** (and before that **akanban**). Old setups keep working:

- `NABAKAN_*` and `AKANBAN_*` variables are still read when no `NAKABAN_*` one is set;
- `nabakan.db` (or `akanban.db`) in the data directory is renamed to `nakaban.db` on start;
- the browser keeps its saved settings.

What changes by hand: the image is now `ghcr.io/tomekpetrykowski/nakaban`, the MCP server name
in new snippets is `nakaban`, snapshots go to `.nakaban/` (delete the old `.nabakan/` folder),
and the plugin is installed as `nakaban` (`/plugin install nakaban --marketplace TomekPetrykowski/nakaban`).
With compose, keep your data by pointing the new file at the old volume:

```yaml
volumes:
  nakaban-data:
    external: true
    name: <project>_nabakan-data # see docker volume ls
```

## Development

```sh
make dev     # Go server on :8080 with the Vite dev server (hot reload)
make test    # go vet, go test, svelte-check
make build   # production UI + bin/nakaban
make docker  # the image, built from this checkout
```

How the code is organised, the domain rules and the working conventions are in
[AGENTS.md](../AGENTS.md).
