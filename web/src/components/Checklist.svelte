<script>
  import Icon from './Icon.svelte'
  import { addChecklistItem, toggleChecklistItem, editChecklistItem, removeChecklistItem, reorderChecklist } from '../lib/store.svelte.js'

  /** @type {{ card: any }} */
  let { card } = $props()

  let newText = $state('')
  let editing = $state(null)
  let editText = $state('')
  let dragId = $state(null)
  let overId = $state(null)

  const done = $derived(card.checklist.filter((i) => i.done).length)

  function add(e) {
    e.preventDefault()
    if (!newText.trim()) return
    addChecklistItem(card, newText.trim())
    newText = ''
  }

  function startEdit(item) {
    editing = item.id
    editText = item.text
  }

  function commitEdit(item) {
    if (editText.trim()) editChecklistItem(card, item, editText.trim())
    editing = null
  }

  function editKey(e, item) {
    if (e.key === 'Enter') commitEdit(item)
    if (e.key === 'Escape') editing = null
  }
</script>

<div class="checklist">
  {#if card.checklist.length}
    <div class="summary">
      <span class="track"><span class="fill" style:inline-size="{(done / card.checklist.length) * 100}%"></span></span>
      <span>{done} of {card.checklist.length} done</span>
    </div>
  {/if}

  <ul>
    {#each card.checklist as item (item.id)}
      <li
        class:done={item.done}
        class:over={overId === item.id && dragId !== item.id}
        draggable={editing !== item.id}
        ondragstart={(e) => {
          dragId = item.id
          e.dataTransfer.effectAllowed = 'move'
          e.dataTransfer.setData('text/x-checklist', item.id)
        }}
        ondragover={(e) => {
          if (!dragId) return
          e.preventDefault()
          overId = item.id
        }}
        ondrop={(e) => {
          e.preventDefault()
          if (dragId && dragId !== item.id) reorderChecklist(card, dragId, item.id)
          dragId = overId = null
        }}
        ondragend={() => (dragId = overId = null)}
      >
        <span class="grip" aria-hidden="true"><Icon name="grip" size={14} /></span>
        <input type="checkbox" checked={item.done} onchange={() => toggleChecklistItem(card, item)} aria-label={item.text} />
        {#if editing === item.id}
          <!-- svelte-ignore a11y_autofocus -->
          <input class="edit" bind:value={editText} onkeydown={(e) => editKey(e, item)} onblur={() => commitEdit(item)} autofocus />
        {:else}
          <button class="text" ondblclick={() => startEdit(item)} onkeydown={(e) => e.key === 'Enter' && startEdit(item)} title="Double-click to edit">
            {item.text}
          </button>
        {/if}
        <button class="remove" onclick={() => removeChecklistItem(card, item)} aria-label="Remove {item.text}">
          <Icon name="x" size={13} />
        </button>
      </li>
    {/each}
  </ul>

  <form onsubmit={add}>
    <input bind:value={newText} placeholder="Add a step" aria-label="New checklist item" />
    <button class="btn" disabled={!newText.trim()}>Add</button>
  </form>
</div>

<style>
  .checklist {
    display: grid;
    gap: var(--space-2);
  }

  .summary {
    display: flex;
    align-items: center;
    gap: var(--space-3);
    font-size: var(--step--1);
    color: var(--ink-2);
  }

  .track {
    flex: 1;
    max-inline-size: 12rem;
    block-size: 5px;
    background: var(--surface-3);
    border-radius: 3px;
    overflow: hidden;
  }

  .fill {
    display: block;
    block-size: 100%;
    background: var(--agent);
  }

  ul {
    list-style: none;
    padding: 0;
  }

  li {
    display: grid;
    grid-template-columns: auto auto 1fr auto;
    align-items: center;
    gap: var(--space-2);
    padding: 0.3rem 0.25rem;
    border-radius: var(--radius-control);
    border-block-start: 2px solid transparent;

    &:hover {
      background: var(--surface-2);

      .grip,
      .remove {
        opacity: 1;
      }
    }

    &.over {
      border-block-start-color: var(--agent);
    }

    &.done .text {
      color: var(--ink-3);
      text-decoration: line-through;
      text-decoration-color: color-mix(in oklch, var(--ink-3) 60%, transparent);
    }
  }

  .grip {
    color: var(--ink-3);
    cursor: grab;
    opacity: 0;
  }

  .text {
    text-align: start;
    cursor: text;
  }

  .remove {
    color: var(--ink-3);
    opacity: 0;
    padding: 0.2rem;
    border-radius: 4px;

    &:hover {
      color: var(--changes);
    }

    &:focus-visible {
      opacity: 1;
    }
  }

  .edit {
    padding: 0.15rem 0.4rem !important;
  }

  form {
    display: flex;
    gap: var(--space-2);
  }

  @media (hover: none) {
    .grip,
    .remove {
      opacity: 1;
    }
  }
</style>
