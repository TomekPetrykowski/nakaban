<script>
  import { untrack } from 'svelte'
  import Icon from './Icon.svelte'
  import McpSnippet from './McpSnippet.svelte'
  import { updateBoard, archiveBoard } from '../lib/store.svelte.js'
  import { go } from '../lib/router.svelte.js'
  import { notify } from '../lib/ui.svelte.js'

  /** @type {{ board: any, onClose: () => void }} */
  let { board, onClose } = $props()

  let dialog
  // The form edits a copy; changes apply on save.
  let name = $state(untrack(() => board.name))
  let description = $state(untrack(() => board.description))
  let confirmArchive = $state(false)

  const hookUrl = $derived(`${location.origin}/api/boards/${board.slug}/attention`)
  const hooks = $derived(
    JSON.stringify(
      {
        hooks: {
          // Output is discarded (UserPromptSubmit output would reach Claude's context) and a
          // missing server never blocks Claude Code.
          Notification: [
            {
              hooks: [
                { type: 'command', command: `curl -s -m 3 -X POST ${hookUrl} -H 'Content-Type: application/json' --data-binary @- >/dev/null 2>&1 || true` },
              ],
            },
          ],
          UserPromptSubmit: [{ hooks: [{ type: 'command', command: `curl -s -m 3 -X DELETE ${hookUrl} >/dev/null 2>&1 || true` }] }],
        },
      },
      null,
      2,
    ),
  )

  $effect(() => {
    dialog.showModal()
  })

  function save(e) {
    e.preventDefault()
    updateBoard(board, { name: name.trim() || board.name, description: description.trim() })
    dialog.close()
  }

  function archive() {
    archiveBoard(board)
    dialog.close()
    go('/')
    notify({ title: `Archived ${board.name}` })
  }
</script>

<dialog class="modal wide" bind:this={dialog} onclose={onClose}>
  <form onsubmit={save}>
    <h2>Board settings</h2>

    <label class="field">
      <span>Name</span>
      <input bind:value={name} required />
    </label>
    <label class="field">
      <span>Description</span>
      <input bind:value={description} placeholder="What this board is for" />
    </label>

    <section>
      <h3>Connect an agent</h3>
      <p class="hint">Run in the repository that belongs to this board.</p>
      <McpSnippet slug={board.slug} />
    </section>

    <details>
      <summary>Flag cards automatically with Claude Code hooks</summary>
      <p class="hint">
        Add to <code>.claude/settings.json</code> in the repository. The current in-progress card gets “Waiting for you” whenever Claude Code waits for input, and
        loses it when you reply.
      </p>
      <pre><code>{hooks}</code></pre>
    </details>

    <section>
      <h3>Snapshot</h3>
      <p class="hint">
        A zip with a markdown file for every card and the images. Unpack it in the repository root to get <code>.nakaban/{board.slug}/</code>. The agent can do
        the same with the <code>export_board</code> tool, and <code>nakaban export -board {board.slug}</code> writes it from the server's command line.
      </p>
      <a class="btn" href="/api/boards/{board.slug}/export.zip" download><Icon name="download" size={14} />Download snapshot</a>
    </section>

    <section class="danger-zone">
      {#if !confirmArchive}
        <button type="button" class="btn danger" onclick={() => (confirmArchive = true)}><Icon name="archive" size={14} />Archive board</button>
      {:else}
        <p>Archive <strong>{board.name}</strong>? It disappears from the board list and the agent can no longer connect to it.</p>
        <div class="row">
          <button type="button" class="btn" onclick={() => (confirmArchive = false)}>Keep board</button>
          <button type="button" class="btn changes" onclick={archive}>Archive board</button>
        </div>
      {/if}
    </section>

    <div class="modal-actions">
      <button type="button" class="btn" onclick={() => dialog.close()}>Cancel</button>
      <button class="btn primary">Save changes</button>
    </div>
  </form>
</dialog>

<style>
  .wide {
    inline-size: min(40rem, calc(100vw - 2rem));
  }

  section {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--space-2);
    justify-items: start;

    > :global(.snippet) {
      justify-self: stretch;
    }
  }

  h3 {
    font-size: var(--step-0);
    font-weight: var(--weight-strong);
  }

  details {
    min-inline-size: 0;
    gap: var(--space-2);

    summary {
      cursor: pointer;
      font-weight: var(--weight-medium);
      font-size: var(--step--1);
    }

    > * + * {
      margin-block-start: var(--space-2);
    }
  }

  pre {
    background: var(--surface-2);
    border: var(--border) solid var(--line);
    border-radius: var(--radius-control);
    padding: var(--space-3);
    overflow-x: auto;
    max-inline-size: 100%;
    font-size: 0.78rem;
  }

  .danger-zone {
    padding-block-start: var(--space-4);
    border-block-start: 1px solid var(--line);

    .row {
      display: flex;
      gap: var(--space-2);
    }
  }
</style>
