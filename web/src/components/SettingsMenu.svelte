<script>
  import Icon from './Icon.svelte'
  import Menu from './Menu.svelte'
  import { settings, enableBrowserNotifications } from '../lib/ui.svelte.js'

  const secure = window.isSecureContext
  const supported = 'Notification' in window
  let denied = $state(supported && Notification.permission === 'denied')
  let open = $state(false)
  let button = $state()

  async function toggleNotifications(e) {
    if (e.currentTarget.checked) {
      const ok = await enableBrowserNotifications()
      if (!ok) {
        e.currentTarget.checked = false
        denied = supported && Notification.permission === 'denied'
      }
    } else {
      settings.browserNotifications = false
    }
  }
</script>

<button bind:this={button} class="btn ghost icon" onclick={() => (open = !open)} aria-label="Preferences" title="Preferences" aria-expanded={open}>
  <Icon name="sliders" size={18} />
</button>

<Menu bind:open anchor={button} label="Preferences">
  <div class="body">
    <fieldset class="theme">
      <legend>Theme</legend>
      <div class="segmented">
        {#each [['system', 'System'], ['light', 'Light'], ['dark', 'Dark']] as [value, label] (value)}
          <label>
            <input type="radio" name="theme" {value} bind:group={settings.theme} />
            <span>{label}</span>
          </label>
        {/each}
      </div>
    </fieldset>

    <label class="toggle">
      <input type="checkbox" bind:checked={settings.sound} />
      <span>
        <strong>Play a sound</strong>
        <small>When the agent waits for you or a card is ready for review.</small>
      </span>
    </label>

    <label class="toggle">
      <input type="checkbox" checked={settings.browserNotifications} disabled={!secure || !supported || denied} onchange={toggleNotifications} />
      <span>
        <strong>Browser notifications</strong>
        {#if !supported}
          <small>This browser does not support notifications.</small>
        {:else if !secure}
          <small class="warn">Browser notifications need HTTPS. Serve nabakan behind a reverse proxy with HTTPS to turn them on.</small>
        {:else if denied}
          <small class="warn">Notifications are blocked for this site. Allow them in the browser's site settings.</small>
        {:else}
          <small>Shown while this tab is in the background.</small>
        {/if}
      </span>
    </label>

    <p class="keys">Press <kbd>?</kbd> for keyboard shortcuts.</p>
  </div>
</Menu>

<style>
  .keys {
    font-size: var(--step--1);
    color: var(--ink-3);
  }

  .body {
    display: grid;
    gap: var(--space-4);
    padding: var(--space-4);
  }

  fieldset {
    border: 0;
    padding: 0;
  }

  legend,
  strong {
    font-size: var(--step--1);
    font-weight: var(--weight-medium);
    margin-block-end: 0.35rem;
  }

  .segmented {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    background: var(--surface-3);
    border-radius: var(--radius-control);
    padding: 3px;

    label {
      position: relative;
    }

    input {
      position: absolute;
      opacity: 0;
    }

    span {
      display: block;
      text-align: center;
      padding: 0.3rem;
      border-radius: 4px;
      font-size: var(--step--1);
      cursor: pointer;
    }

    input:checked + span {
      background: var(--surface);
      font-weight: var(--weight-medium);
      box-shadow: var(--shadow-card);
    }

    input:focus-visible + span {
      outline: 2px solid var(--focus);
    }
  }

  .toggle {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: var(--space-3);
    align-items: start;

    input {
      margin-block-start: 0.15rem;
    }

    span {
      display: grid;
      gap: 0.1rem;
    }

    strong {
      margin: 0;
    }

    small {
      color: var(--ink-2);
      font-size: var(--step--2);
    }

    .warn {
      color: var(--you-strong);
    }
  }
</style>
