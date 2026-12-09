// Small shared UI state: drag in progress, lightbox, settings, toasts and notifications.

export const drag = $state({ id: null, kind: null })

export const lightbox = $state({ src: null, caption: '' })

export function openLightbox(src, caption = '') {
  lightbox.src = src
  lightbox.caption = caption
}

// ---------- settings ----------

const SETTINGS_KEY = 'nakaban.settings'
// Settings saved under the project's earlier names.
for (const old of ['nabakan.settings', 'akanban.settings']) {
  if (localStorage.getItem(SETTINGS_KEY) === null && localStorage.getItem(old) !== null) {
    localStorage.setItem(SETTINGS_KEY, localStorage.getItem(old))
  }
  localStorage.removeItem(old)
}

function loadSettings() {
  try {
    return { theme: 'system', sound: true, browserNotifications: false, ...JSON.parse(localStorage.getItem(SETTINGS_KEY) ?? '{}') }
  } catch {
    return { theme: 'system', sound: true, browserNotifications: false }
  }
}

export const settings = $state(loadSettings())

$effect.root(() => {
  $effect(() => {
    localStorage.setItem(SETTINGS_KEY, JSON.stringify(settings))
    const root = document.documentElement
    if (settings.theme === 'system') delete root.dataset.theme
    else root.dataset.theme = settings.theme
  })
})

export async function enableBrowserNotifications() {
  if (!('Notification' in window) || !window.isSecureContext) return false
  const result = Notification.permission === 'granted' ? 'granted' : await Notification.requestPermission()
  settings.browserNotifications = result === 'granted'
  return settings.browserNotifications
}

// ---------- toasts & notifications ----------

export const toasts = $state([])
let toastSeq = 0

export function dismissToast(id) {
  const i = toasts.findIndex((t) => t.id === id)
  if (i >= 0) toasts.splice(i, 1)
}

/**
 * Tell the user something happened.
 * kind: 'attention' | 'review' | 'info' | 'error'
 */
export function notify({ kind = 'info', title, body = '', href = null }) {
  const id = ++toastSeq
  toasts.push({ id, kind, title, body, href })
  setTimeout(() => dismissToast(id), kind === 'attention' ? 12000 : 6000)

  if (kind === 'attention' || kind === 'review') {
    if (settings.sound) chime(kind)
    if (settings.browserNotifications && 'Notification' in window && Notification.permission === 'granted' && document.hidden) {
      const n = new Notification(title, { body, tag: href ?? undefined })
      n.onclick = () => {
        window.focus()
        if (href) location.hash = href.replace(/^#/, '')
      }
    }
  }
}

let audio = null
function chime(kind) {
  try {
    audio ??= new AudioContext()
    const t = audio.currentTime
    const notes = kind === 'attention' ? [880, 1175] : [660]
    notes.forEach((f, i) => {
      const osc = audio.createOscillator()
      const gain = audio.createGain()
      osc.frequency.value = f
      osc.type = 'sine'
      gain.gain.setValueAtTime(0.0001, t + i * 0.14)
      gain.gain.exponentialRampToValueAtTime(0.12, t + i * 0.14 + 0.02)
      gain.gain.exponentialRampToValueAtTime(0.0001, t + i * 0.14 + 0.35)
      osc.connect(gain).connect(audio.destination)
      osc.start(t + i * 0.14)
      osc.stop(t + i * 0.14 + 0.4)
    })
  } catch {
    // Audio can be blocked until the user interacts with the page; the toast still shows.
  }
}
