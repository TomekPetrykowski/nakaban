<script>
  import Icon from './Icon.svelte'

  /** @type {{ slug: string }} */
  let { slug } = $props()

  let tab = $state('cli')
  let copied = $state(false)

  const url = $derived(`${location.origin}/mcp/b/${slug}`)
  const snippets = $derived({
    cli: `claude mcp add --transport http nabakan ${url}`,
    json: JSON.stringify({ mcpServers: { nabakan: { type: 'http', url } } }, null, 2),
  })

  async function copy() {
    try {
      await navigator.clipboard.writeText(snippets[tab])
      copied = true
      setTimeout(() => (copied = false), 1600)
    } catch {
      // Clipboard needs a secure context; the text stays selectable.
    }
  }
</script>

<div class="snippet">
  <div class="tabs" role="tablist" aria-label="Setup method">
    <button type="button" role="tab" aria-selected={tab === 'cli'} onclick={() => (tab = 'cli')}>Claude Code command</button>
    <button type="button" role="tab" aria-selected={tab === 'json'} onclick={() => (tab = 'json')}>.mcp.json</button>
    <span class="spacer"></span>
    <button type="button" class="copy" onclick={copy}>
      <Icon name={copied ? 'check' : 'copy'} size={14} />
      {copied ? 'Copied' : 'Copy'}
    </button>
  </div>
  <pre><code>{snippets[tab]}</code></pre>
</div>

<style>
  .snippet {
    border: var(--border) solid var(--line);
    border-radius: var(--radius-control);
    overflow: hidden;
    background: var(--surface-2);
  }

  .tabs {
    display: flex;
    align-items: center;
    gap: var(--space-1);
    padding: var(--space-1);
    border-block-end: 1px solid var(--line);

    button {
      padding: 0.25rem 0.55rem;
      border-radius: 4px;
      font-size: var(--step--2);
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

    .copy {
      display: inline-flex;
      align-items: center;
      gap: 0.3rem;
    }
  }

  pre {
    margin: 0;
    padding: var(--space-3);
    overflow-x: auto;
    font-size: 0.8rem;
    line-height: 1.55;
    user-select: all;
  }
</style>
