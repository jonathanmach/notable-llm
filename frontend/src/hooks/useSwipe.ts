import { useRef } from 'react'

export function useSwipe({
  onLeft,
  onRight,
  threshold = 50,
}: {
  onLeft?: () => void
  onRight?: () => void
  threshold?: number
}) {
  const startX = useRef<number | null>(null)

  return {
    onTouchStart: (e: React.TouchEvent) => {
      startX.current = e.touches[0].clientX
    },
    onTouchEnd: (e: React.TouchEvent) => {
      if (startX.current === null) return
      const delta = e.changedTouches[0].clientX - startX.current
      if (Math.abs(delta) >= threshold) {
        if (delta < 0) onLeft?.()
        else onRight?.()
      }
      startX.current = null
    },
  }
}
