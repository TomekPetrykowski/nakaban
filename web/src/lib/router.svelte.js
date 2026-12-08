// Tiny hash router: #/  ·  #/b/<slug>  ·  #/b/<slug>/c/<card-id>

function parse() {
  const parts = location.hash.replace(/^#/, '').split('/').filter(Boolean).map(decodeURIComponent)
  if (parts[0] === 'b' && parts[1]) {
    return { page: 'board', slug: parts[1], card: parts[2] === 'c' ? (parts[3] ?? null) : null }
  }
  return { page: 'home', slug: null, card: null }
}

export const route = $state(parse())

addEventListener('hashchange', () => Object.assign(route, parse()))

export const href = (path) => '#' + path
export const boardHref = (slug) => href(`/b/${slug}`)
export const cardHref = (slug, id) => href(`/b/${slug}/c/${id}`)

export function go(path) {
  location.hash = path
}
