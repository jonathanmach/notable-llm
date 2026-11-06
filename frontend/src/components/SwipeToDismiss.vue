<script setup lang="ts">
import { ref } from 'vue'

/**
 * iOS-style swipe-to-reveal. Dragging left uncovers an action button; tapping it
 * slides the card away and emits `dismiss`. The destructive action is a normal
 * click, never part of the gesture itself.
 */
const props = withDefaults(defineProps<{ actionLabel?: string }>(), { actionLabel: 'Abandon' })
const emit = defineEmits<{ dismiss: [] }>()

const ACTION_WIDTH = 96
const dx = ref(0)
const dragging = ref(false)
let startX: number | null = null
let base = 0
let moved = false

function down(e: PointerEvent) {
  startX = e.clientX
  base = dx.value
  moved = false
  dragging.value = true
}
function move(e: PointerEvent) {
  if (startX === null) return
  const delta = e.clientX - startX
  if (Math.abs(delta) > 4 && !moved) {
    moved = true
    ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
  }
  if (moved) dx.value = Math.min(0, Math.max(-ACTION_WIDTH, base + delta))
}
function up() {
  if (startX === null) return
  startX = null
  dragging.value = false
  dx.value = dx.value <= -ACTION_WIDTH / 2 ? -ACTION_WIDTH : 0
}
function clickCapture(e: MouseEvent) {
  // After a drag, or while the action is showing, swallow the click.
  if (moved || dx.value !== 0) {
    e.stopPropagation()
    e.preventDefault()
    moved = false
    if (dx.value !== 0) dx.value = 0
  }
}
function act() {
  dx.value = -window.innerWidth
  window.setTimeout(() => emit('dismiss'), 180)
}
</script>

<template>
  <div class="relative overflow-hidden rounded-[10px]">
    <button
      type="button"
      class="absolute inset-y-0 right-0 border-0 bg-pen-red text-card font-bold text-sm"
      :style="{ width: ACTION_WIDTH + 'px' }"
      @click="act"
    >
      {{ props.actionLabel }}
    </button>
    <div
      :style="{
        transform: `translateX(${dx}px)`,
        transition: dragging ? 'none' : 'transform 0.2s ease',
        touchAction: 'pan-y',
      }"
      @pointerdown="down"
      @pointermove="move"
      @pointerup="up"
      @pointercancel="up"
      @click.capture="clickCapture"
    >
      <slot />
    </div>
  </div>
</template>
