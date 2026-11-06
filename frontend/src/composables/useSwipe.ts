export function useSwipe(opts: { onLeft?: () => void; onRight?: () => void; threshold?: number }) {
  const threshold = opts.threshold ?? 50
  let startX: number | null = null
  let startY = 0
  return {
    touchstart(e: TouchEvent) {
      startX = e.touches[0].clientX
      startY = e.touches[0].clientY
    },
    touchend(e: TouchEvent) {
      if (startX === null) return
      const dx = e.changedTouches[0].clientX - startX
      const dy = e.changedTouches[0].clientY - startY
      startX = null
      // Ignore mostly-vertical gestures (scrolling)
      if (Math.abs(dx) < threshold || Math.abs(dy) > Math.abs(dx)) return
      if (dx < 0) opts.onLeft?.()
      else opts.onRight?.()
    },
  }
}
