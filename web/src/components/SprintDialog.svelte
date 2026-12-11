<script>
  import { untrack } from 'svelte'
  import { startSprint, updateSprint, sprintsOf } from '../lib/store.svelte.js'

  /** @type {{ board: any, sprint?: any, onClose: () => void }} */
  let { board, sprint = null, onClose } = $props()

  let dialog
  const initial = untrack(
    () => sprint ?? { name: `Sprint ${sprintsOf(board).length + 1}`, goal: '', startsOn: new Date().toISOString().slice(0, 10), endsOn: '' },
  )
  let name = $state(initial.name)
  let goal = $state(initial.goal)
  let startsOn = $state(initial.startsOn ?? '')
  let endsOn = $state(initial.endsOn ?? '')

  const datesValid = $derived(!startsOn || !endsOn || endsOn >= startsOn)

  $effect(() => {
    dialog.showModal()
  })

  function submit(e) {
    e.preventDefault()
    if (!name.trim() || !datesValid) return
    const values = { name: name.trim(), goal: goal.trim(), startsOn: startsOn || null, endsOn: endsOn || null }
    if (sprint) updateSprint(sprint, values)
    else startSprint(board, values)
    dialog.close()
  }
</script>

<dialog class="modal" bind:this={dialog} onclose={onClose}>
  <form onsubmit={submit}>
    <h2>{sprint ? 'Edit sprint' : 'Start a sprint'}</h2>
    {#if !sprint}
      <p class="hint">
        Cards you move from the backlog to todo join this sprint. Work already in progress joins it now. The agent sees the sprint and its goal.
      </p>
    {/if}
    <label class="field">
      <span>Name</span>
      <input bind:value={name} required />
    </label>
    <label class="field">
      <span>Goal</span>
      <textarea bind:value={goal} rows="2" placeholder="What should be true when this sprint ends?"></textarea>
      <small>Shown above the board and given to the agent as context.</small>
    </label>
    <div class="dates">
      <label class="field">
        <span>Starts <small class="muted">(optional)</small></span>
        <input type="date" bind:value={startsOn} />
      </label>
      <label class="field">
        <span>Ends <small class="muted">(optional)</small></span>
        <input type="date" bind:value={endsOn} min={startsOn || undefined} />
      </label>
    </div>
    {#if !datesValid}<p class="error">The end date is before the start date.</p>{/if}
    <div class="modal-actions">
      <button type="button" class="btn" onclick={() => dialog.close()}>Cancel</button>
      <button class="btn primary" disabled={!name.trim() || !datesValid}>{sprint ? 'Save changes' : 'Start sprint'}</button>
    </div>
  </form>
</dialog>

<style>
  .dates {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: var(--space-3);
  }

  .error {
    color: var(--changes);
    font-size: var(--step--1);
  }
</style>
