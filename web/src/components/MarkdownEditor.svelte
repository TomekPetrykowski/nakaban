<script>
  import Markdown from './Markdown.svelte'
  import Icon from './Icon.svelte'
  import { uploadImage } from '../lib/store.svelte.js'
  import { notify } from '../lib/ui.svelte.js'

  /**
   * @type {{
   *   value: string,
   *   card: any,
   *   placeholder?: string,
   *   rows?: number,
   *   label: string,
   *   autofocus?: boolean,
   *   onsubmit?: () => void,
   *   action?: string,
   * }}
   */
  let { value = $bindable(''), card, placeholder = '', rows = 4, label, autofocus = false, onsubmit, action = 'send' } = $props()

  // Ctrl/Cmd+Enter sends: the given action, or else the surrounding form.
  function keydown(e) {
    if (e.key !== 'Enter' || !(e.ctrlKey || e.metaKey)) return
    e.preventDefault()
    if (onsubmit) onsubmit()
    else /** @type {HTMLElement} */ (e.currentTarget).closest('form')?.requestSubmit()
  }

  const shortcut = /Mac|iPhone|iPad/.test(navigator.platform) ? '⌘ Enter' : 'Ctrl Enter'

  let tab = $state('write')
  let textarea = $state()
  let uploading = $state(0)
  let dragOver = $state(false)
  let fileInput

  $effect(() => {
    if (autofocus) textarea?.focus()
  })

  async function insertImages(files) {
    const images = [...files].filter((f) => f.type.startsWith('image/'))
    if (!images.length) return false
    for (const file of images) {
      // Insert at the cursor, not at the end of the text.
      const start = textarea?.selectionStart ?? value.length
      const end = textarea?.selectionEnd ?? value.length
      uploading++
      try {
        const id = await uploadImage(card, file)
        const name = (file.name || 'image.png').replace(/[[\]]/g, '')
        const snippet = `${start > 0 && value[start - 1] !== '\n' ? '\n' : ''}![${name}](/files/${id})\n`
        value = value.slice(0, start) + snippet + value.slice(end)
        const caret = start + snippet.length
        requestAnimationFrame(() => textarea?.setSelectionRange(caret, caret))
      } catch (err) {
        notify({ kind: 'error', title: 'Image not attached', body: err.message })
      } finally {
        uploading--
      }
    }
    return true
  }

  function paste(e) {
    if (e.clipboardData?.files?.length) {
      e.preventDefault()
      insertImages(e.clipboardData.files)
    }
  }

  function drop(e) {
    dragOver = false
    if (e.dataTransfer?.files?.length) {
      e.preventDefault()
      insertImages(e.dataTransfer.files)
    }
  }

  function dragover(e) {
    if (e.dataTransfer?.types?.includes('Files')) {
      e.preventDefault()
      dragOver = true
    }
  }
</script>

<div class="editor" class:drag-over={dragOver}>
  <div class="bar" role="tablist" aria-label={label}>
    <button type="button" role="tab" aria-selected={tab === 'write'} onclick={() => (tab = 'write')}>Write</button>
    <button type="button" role="tab" aria-selected={tab === 'preview'} onclick={() => (tab = 'preview')}>Preview</button>
    <span class="spacer"></span>
    <button type="button" class="attach" onclick={() => fileInput.click()} title="Attach an image">
      <Icon name="image" size={14} />
      <span class="visually-hidden">Attach an image</span>
    </button>
    <input bind:this={fileInput} type="file" accept="image/*" multiple hidden onchange={(e) => insertImages(e.currentTarget.files)} />
  </div>

  {#if tab === 'write'}
    <textarea
      bind:this={textarea}
      bind:value
      {rows}
      {placeholder}
      aria-label={label}
      onpaste={paste}
      ondrop={drop}
      ondragover={dragover}
      ondragleave={() => (dragOver = false)}
      onkeydown={keydown}
    ></textarea>
    <p class="help">
      {#if uploading}
        Uploading {uploading} {uploading === 1 ? 'image' : 'images'}…
      {:else}
        Markdown. Paste or drop images. <kbd>{shortcut}</kbd> to {action}.
      {/if}
    </p>
  {:else}
    <div class="preview">
      <Markdown source={value} empty="Nothing to preview." />
    </div>
  {/if}
</div>

<style>
  .editor {
    border: var(--border) solid var(--line-strong);
    border-radius: var(--radius-control);
    background: var(--surface);
    overflow: hidden;

    &:focus-within {
      border-color: var(--focus);
      box-shadow: 0 0 0 var(--border) var(--focus);
    }

    &.drag-over {
      border-color: var(--agent);
      background: var(--agent-soft);
    }
  }

  .bar {
    display: flex;
    align-items: center;
    gap: 2px;
    padding: 3px;
    background: var(--surface-2);
    border-block-end: 1px solid var(--line);

    button {
      padding: 0.2rem 0.6rem;
      border-radius: 4px;
      font-size: 0.78rem;
      font-weight: var(--weight-medium);
      color: var(--ink-2);

      &:hover {
        color: var(--ink);
      }

      &[aria-selected='true'] {
        background: var(--surface);
        color: var(--ink);
        box-shadow: var(--shadow-card);
      }
    }

    .attach {
      padding: 0.25rem 0.4rem;
    }
  }

  textarea {
    display: block;
    border: 0;
    border-radius: 0;
    min-block-size: 4.5rem;
    background: transparent;

    &:focus-visible {
      outline: none;
    }
  }

  .help {
    padding: 0.2rem 0.6rem 0.35rem;
    font-size: 0.72rem;
    color: var(--ink-3);
  }

  .preview {
    padding: var(--space-3);
    min-block-size: 4.5rem;
  }
</style>
