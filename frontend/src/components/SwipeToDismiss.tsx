import { useRef, useState } from 'react'
import type { ReactNode, PointerEvent, MouseEvent } from 'react'

const ACTION_WIDTH = 96 // px of red action revealed behind the card
const OPEN_THRESHOLD = ACTION_WIDTH / 2

/**
 * iOS-style swipe-to-reveal. Dragging the card left uncovers an action button
 * (default "Abandon"); tapping it slides the card off and invokes `onDismiss`.
 *
 * The destructive action lives on a normal click, never inside the swipe
 * gesture itself — calling a blocking `confirm()` mid-pointer-event cancels the
 * gesture and leaves the card stuck, so we deliberately avoid that.
 */
export function SwipeToDismiss({
  onDismiss,
  actionLabel = 'Abandon',
  children,
}: {
  onDismiss: () => void
  actionLabel?: string
  children: ReactNode
}) {
  const [dx, setDx] = useState(0)
  const [dragging, setDragging] = useState(false)
  const startX = useRef<number | null>(null)
  const base = useRef(0) // dx when the drag started (so an open card keeps its offset)
  const moved = useRef(false)

  const onPointerDown = (e: PointerEvent) => {
    startX.current = e.clientX
    base.current = dx
    moved.current = false
    setDragging(true)
    // Don't setPointerCapture here — it would redirect pointerup away from
    // child buttons and suppress their synthesized click on desktop (mice
    // require pointerdown+pointerup on the same element for a click). We
    // capture only once a real drag begins (see onPointerMove).
  }

  const onPointerMove = (e: PointerEvent) => {
    if (startX.current === null) return
    const delta = e.clientX - startX.current
    if (Math.abs(delta) > 4 && !moved.current) {
      moved.current = true
      e.currentTarget.setPointerCapture(e.pointerId)
    }
    if (moved.current) {
      setDx(Math.min(0, Math.max(-ACTION_WIDTH, base.current + delta)))
    }
  }

  const endDrag = () => {
    if (startX.current === null) return
    startX.current = null
    setDragging(false)
    setDx(dx <= -OPEN_THRESHOLD ? -ACTION_WIDTH : 0)
  }

  const onClickCapture = (e: MouseEvent) => {
    // After a drag, or while the action is revealed, swallow the click so it
    // doesn't fall through to the card (which would resume the quiz).
    if (moved.current || dx !== 0) {
      e.stopPropagation()
      moved.current = false
      if (dx !== 0) setDx(0) // tapping the card body closes the action
    }
  }

  const handleAbandon = () => {
    setDx(-window.innerWidth) // slide the card off…
    window.setTimeout(onDismiss, 180) // …then delete once the animation has run
  }

  return (
    <div className="relative overflow-hidden rounded-xl">
      <button
        type="button"
        onClick={handleAbandon}
        style={{ width: ACTION_WIDTH }}
        className="absolute inset-y-0 right-0 flex items-center justify-center bg-red-500 hover:bg-red-600 text-white font-medium text-sm rounded-r-xl"
      >
        {actionLabel}
      </button>
      <div
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={endDrag}
        onPointerCancel={endDrag}
        onClickCapture={onClickCapture}
        style={{
          transform: `translateX(${dx}px)`,
          transition: dragging ? 'none' : 'transform 0.2s ease',
          touchAction: 'pan-y',
        }}
      >
        {children}
      </div>
    </div>
  )
}
