<script setup lang="ts">
import { computed } from 'vue'
import { fmtShortDay, fmtDay, plural } from '../lib/format'

const props = defineProps<{ points: Array<{ date: string; pct: number }> }>()

const W = 318
const H = 140
const x = (i: number, n: number) => (n <= 1 ? W / 2 : 6 + (i * (W - 12)) / (n - 1))
const y = (pct: number) => 130 - Math.max(0, Math.min(100, pct)) * 1.2

const dots = computed(() =>
  props.points.map((p, i) => ({ x: x(i, props.points.length), y: y(p.pct), p })),
)
const line = computed(() => dots.value.map(d => `${d.x.toFixed(1)},${d.y.toFixed(1)}`).join(' '))
const labels = computed(() => {
  const n = props.points.length
  if (!n) return []
  const idx = n === 1 ? [0] : n === 2 ? [0, 1] : [0, Math.floor((n - 1) / 2), n - 1]
  return idx.map(i => fmtShortDay(props.points[i].date))
})
const aria = computed(() => {
  if (!props.points.length) return ''
  const vals = props.points.map(p => Math.round(p.pct))
  return `${plural(vals.length, 'quiz', 'quizzes')} between ${fmtDay(props.points[0].date)} and ${fmtDay(props.points[props.points.length - 1].date)}, scores from ${Math.min(...vals)} to ${Math.max(...vals)} percent`
})
</script>

<template>
  <section class="card graph-paper p-4 flex flex-col gap-2.5">
    <div class="flex justify-between items-baseline">
      <h2 class="m-0 text-lg font-extrabold">Scores over time</h2>
      <span class="text-[13px] muted">{{ plural(points.length, 'quiz', 'quizzes') }}</span>
    </div>
    <svg :viewBox="`0 0 ${W} ${H}`" class="w-full h-auto" role="img" :aria-label="aria">
      <line x1="0" :y1="y(70)" :x2="W" :y2="y(70)" stroke="var(--line)" stroke-dasharray="3 5" />
      <polyline v-if="dots.length > 1" :points="line" fill="none" stroke="var(--accent)" stroke-width="2.5" stroke-linejoin="round" stroke-linecap="round" />
      <circle v-for="(d, i) in dots" :key="i" :cx="d.x" :cy="d.y" r="3.5" fill="var(--card)" stroke="var(--accent)" stroke-width="2">
        <title>{{ fmtDay(d.p.date) }}: {{ Math.round(d.p.pct) }}%</title>
      </circle>
    </svg>
    <div class="flex justify-between text-[13px] muted">
      <span v-for="(l, i) in labels" :key="i">{{ l }}</span>
    </div>
  </section>
</template>
