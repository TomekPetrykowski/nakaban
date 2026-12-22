<script>
  /** @type {{ name: string, size?: number, label?: string }} */
  let { name, size = 16, label = '' } = $props()

  // A classic eight-tooth cog with a hole, built from geometry.
  function cog() {
    const teeth = 8,
      outer = 7,
      inner = 5.3,
      cx = 8,
      cy = 8
    const pts = []
    for (let i = 0; i < teeth; i++) {
      const a = (i / teeth) * Math.PI * 2
      const w = Math.PI / teeth
      for (const [r, da] of [
        [inner, -w * 0.62],
        [outer, -w * 0.34],
        [outer, w * 0.34],
        [inner, w * 0.62],
      ]) {
        pts.push(`${(cx + r * Math.cos(a + da)).toFixed(2)} ${(cy + r * Math.sin(a + da)).toFixed(2)}`)
      }
    }
    return `M${pts.join('L')}Z M10.2 8a2.2 2.2 0 1 1-4.4 0 2.2 2.2 0 0 1 4.4 0Z`
  }

  const paths = {
    cog: cog(),
    agent: 'M8 2.5v2M5 4.5h6a2 2 0 0 1 2 2v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4a2 2 0 0 1 2-2ZM6.2 8.2h.01M9.8 8.2h.01M1.5 7.5v2M14.5 7.5v2',
    user: 'M8 8a2.75 2.75 0 1 0 0-5.5A2.75 2.75 0 0 0 8 8ZM3 13.5c.6-2.3 2.6-3.6 5-3.6s4.4 1.3 5 3.6',
    terminal: 'M2.5 3.5h11v9h-11zM5 6.5l2 1.75L5 10M8.5 10.5H11',
    comment: 'M2.5 3.5h11v7h-6l-3 2.5v-2.5h-2z',
    image: 'M2.5 3.5h11v9h-11zM2.5 10.5l3-3 2.5 2.5 2-2 3.5 3.5M10.5 6.5h.01',
    check: 'M3.5 8.5l3 3 6-7',
    x: 'M4 4l8 8M12 4l-8 8',
    plus: 'M8 3v10M3 8h10',
    sliders: 'M2.5 4.5h6M11.5 4.5h2M2.5 11.5h2M7.5 11.5h6M10 3v3M6 10v3',
    copy: 'M5.5 5.5h8v8h-8zM10.5 5.5v-3h-8v8h3',
    chevronLeft: 'M10 3L5 8l5 5',
    chevronDown: 'M3.5 6l4.5 4.5L12.5 6',
    trash: 'M3 4.5h10M6.5 4.5V3h3v1.5M4.5 4.5l.7 9h5.6l.7-9',
    archive: 'M2 3h12v3H2zM3 6v7.5h10V6M6.5 9h3',
    download: 'M8 2.5v8M4.5 7L8 10.5 11.5 7M3 13.5h10',
    bell: 'M4 10.5V7a4 4 0 0 1 8 0v3.5l1.25 1.75H2.75zM6.5 13.75a1.6 1.6 0 0 0 3 0',
    flag: 'M3.5 14V2.5M3.5 3h8l-1.75 3 1.75 3h-8',
    calendar: 'M2.5 3.5h11v10h-11zM2.5 6.5h11M5.5 2v3M10.5 2v3',
    inbox: 'M2.5 9.5l2-6h7l2 6v4h-11zM2.5 9.5h3l1 1.5h3l1-1.5h3',
    grip: 'M6 4h.01M10 4h.01M6 8h.01M10 8h.01M6 12h.01M10 12h.01',
    arrowBack: 'M13 8H3M7 4L3 8l4 4',
    edit: 'M10.5 2.5l3 3-8 8h-3v-3z',
    search: 'M7 12a5 5 0 1 0 0-10 5 5 0 0 0 0 10ZM14 14l-3.5-3.5',
    sparkle: 'M8 2v12M2 8h12',
  }
</script>

<svg
  width={size}
  height={size}
  viewBox="0 0 16 16"
  fill="none"
  stroke="currentColor"
  stroke-width={name === 'cog' ? 1.3 : 1.5}
  stroke-linecap="round"
  stroke-linejoin="round"
  aria-hidden={label ? undefined : 'true'}
  role={label ? 'img' : undefined}
  aria-label={label || undefined}
>
  <path d={paths[name] ?? ''} />
</svg>
