// Notebook tab colours: pastel "sticky tab" shades that read with dark ink.
export const TAB_COLORS = ['#FFE75A', '#BFE3D0', '#FDC9C9', '#CFDDF2', '#FFD3A8', '#E2D4F5']

function luminance(hex: string): number {
  const m = /^#?([0-9a-f]{6})$/i.exec(hex.trim())
  if (!m) return 1
  const n = parseInt(m[1], 16)
  const ch = [(n >> 16) & 255, (n >> 8) & 255, n & 255].map(v => {
    const c = v / 255
    return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4
  })
  return 0.2126 * ch[0] + 0.7152 * ch[1] + 0.0722 * ch[2]
}

/** Background + readable text colour for a notebook tab. Older folders may use saturated colours. */
export function tabStyle(color: string | undefined | null): { background: string; color: string } {
  const bg = color || TAB_COLORS[0]
  return { background: bg, color: luminance(bg) > 0.35 ? '#1F2328' : '#FFFFFF' }
}
