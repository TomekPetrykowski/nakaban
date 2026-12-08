<script>
  import McpSnippet from './McpSnippet.svelte'
  import { createBoard, data } from '../lib/store.svelte.js'
  import { slugify, keyFromName } from '../lib/format.js'
  import { boardHref } from '../lib/router.svelte.js'

  /** @type {{ onClose: () => void }} */
  let { onClose } = $props()

  let dialog
  let name = $state('')
  let slugEdited = $state(false)
  let keyEdited = $state(false)
  let slugInput = $state('')
  let keyInput = $state('')
  let created = $state(null)
  let error = $state('')
  let saving = $state(false)

  const slug = $derived(slugEdited ? slugInput : slugify(name))
  const key = $derived(keyEdited ? keyInput : keyFromName(name))
  const slugTaken = $derived(data.boards.some((b) => b.slug === slug))
  const valid = $derived(name.trim() && /^[a-z0-9-]+$/.test(slug) && !slugTaken && /^[A-Z0-9]{1,4}$/.test(key))

  $effect(() => {
    dialog.showModal()
  })

  async function submit(e) {
    e.preventDefault()
    if (!valid || saving) return
    saving = true
    error = ''
    try {
      created = await createBoard({ name: name.trim(), slug, key })
    } catch (err) {
      error = err.message
    } finally {
      saving = false
    }
  }
</script>

<dialog class="modal" bind:this={dialog} onclose={onClose}>
  {#if !created}
    <form onsubmit={submit}>
      <h2>New board</h2>
      <p class="hint">Use one board per repository. The agent working in that repository connects to it.</p>
      <label class="field">
        <span>Name</span>
        <input bind:value={name} placeholder="e.g. homelab" required autocomplete="off" />
      </label>
      <div class="row">
        <label class="field">
          <span>Address</span>
          <input
            value={slug}
            oninput={(e) => {
              slugEdited = true
              slugInput = e.currentTarget.value
            }}
            pattern="[a-z0-9\-]+"
            placeholder="homelab"
          />
          {#if slugTaken}
            <small class="error">A board with this address already exists.</small>
          {:else}
            <small>Lowercase letters, digits and dashes. Used in the MCP address.</small>
          {/if}
        </label>
        <label class="field key">
          <span>Card prefix</span>
          <input
            value={key}
            oninput={(e) => {
              keyEdited = true
              keyInput = e.currentTarget.value.toUpperCase()
            }}
            maxlength="4"
            placeholder="HL"
          />
          <small>{key || 'HL'}-1, {key || 'HL'}-2…</small>
        </label>
      </div>
      {#if error}
        <p class="error" role="alert">{error}</p>
      {/if}
      <div class="modal-actions">
        <button type="button" class="btn" onclick={() => dialog.close()}>Cancel</button>
        <button class="btn primary" disabled={!valid || saving}>Create board</button>
      </div>
    </form>
  {:else}
    <div class="modal-body">
      <h2>Connect an agent to {created.name}</h2>
      <p class="hint">Run this in the repository the agent works in. The agent then sees only this board.</p>
      <McpSnippet slug={created.slug} />
      <div class="modal-actions">
        <button class="btn" onclick={() => dialog.close()}>Close</button>
        <a class="btn primary" href={boardHref(created.slug)} onclick={() => dialog.close()}>Open board</a>
      </div>
    </div>
  {/if}
</dialog>

<style>
  .row {
    display: grid;
    grid-template-columns: 1fr 8rem;
    gap: var(--space-3);
    align-items: start;
  }

  .error {
    color: var(--changes) !important;
  }

  a.btn {
    text-decoration: none;
  }
</style>
