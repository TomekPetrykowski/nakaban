export const STATUSES = [
  { id: 'backlog', label: 'Backlog' },
  { id: 'todo', label: 'Todo' },
  { id: 'in-progress', label: 'In progress' },
  { id: 'accepting', label: 'Accepting' },
  { id: 'finished', label: 'Finished' },
]

export const statusLabel = (id) => STATUSES.find((s) => s.id === id)?.label ?? id

export function relTime(iso) {
  if (!iso) return ''
  const s = (Date.now() - new Date(iso).getTime()) / 1000
  if (s < 45) return 'just now'
  const m = Math.round(s / 60)
  if (m < 60) return `${m} min ago`
  const h = Math.round(m / 60)
  if (h < 24) return `${h} h ago`
  const d = Math.round(h / 24)
  if (d < 14) return d === 1 ? 'yesterday' : `${d} days ago`
  return new Date(iso).toLocaleDateString('en-GB', { day: 'numeric', month: 'short' })
}

export function dateTime(iso) {
  if (!iso) return ''
  return new Date(iso).toLocaleString('en-GB', {
    day: 'numeric',
    month: 'short',
    hour: '2-digit',
    minute: '2-digit',
  })
}

export function slugify(s) {
  return s
    .toLowerCase()
    .normalize('NFKD')
    .replace(/[̀-ͯ]/g, '')
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
    .slice(0, 40)
}

export function keyFromName(s) {
  const words = s
    .trim()
    .split(/[\s\-_]+/)
    .filter(Boolean)
  const k = words.length > 1 ? words.map((w) => w[0]).join('') : (words[0] ?? '').slice(0, 2)
  return k
    .toUpperCase()
    .replace(/[^A-Z0-9]/g, '')
    .slice(0, 4)
}

/** Whole days from today until a YYYY-MM-DD date (negative when it is past). */
export function daysLeft(ymd) {
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  const end = new Date(`${ymd}T00:00:00`)
  return Math.round((end.getTime() - today.getTime()) / 86_400_000)
}

export function shortDate(value) {
  if (!value) return ''
  const d = value.length === 10 ? new Date(`${value}T00:00:00`) : new Date(value)
  return d.toLocaleDateString('en-GB', { day: 'numeric', month: 'short' })
}

/** First line of markdown as plain text, for one-line previews. */
export function firstLinePlain(md) {
  const line = (md ?? '').trim().split('\n')[0]
  return line
    .replace(/!\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/^\s*(#{1,6}|>|[-*+]|\d+\.)\s+/, '')
    .replace(/[*_`~]/g, '')
    .trim()
}
