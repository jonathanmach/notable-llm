<script setup lang="ts">
import { computed } from 'vue'
import type { FolderAnalytics } from '../api/client'
import { fmtDay, fmtTime, modeLabel, pct } from '../lib/format'

const props = withDefaults(defineProps<{ history: FolderAnalytics['history']; limit?: number }>(), { limit: 12 })

const rows = computed(() => props.history.slice().reverse().slice(0, props.limit))
</script>

<template>
  <div class="card px-4 py-1">
    <RouterLink
      v-for="h in rows"
      :key="h.attempt_id"
      :to="`/attempts/${h.attempt_id}/results`"
      class="row-divider flex items-center justify-between gap-3 min-h-[60px] py-2 no-underline text-ink hover:text-ink"
    >
      <span class="flex flex-col min-w-0">
        <span class="text-base font-semibold truncate">{{ h.quiz_name || 'Quick quiz' }}</span>
        <span class="text-[13px] muted">{{ fmtDay(h.completed_at) }}, {{ fmtTime(h.completed_at) }} · {{ modeLabel(h.mode) }}</span>
      </span>
      <span
        class="hand text-[22px] font-bold tabular-nums shrink-0"
        :style="{ color: pct(h.score, h.total) >= 70 ? 'var(--accent)' : 'var(--pen-red)' }"
      >{{ h.score }}/{{ h.total }}</span>
    </RouterLink>
  </div>
</template>
