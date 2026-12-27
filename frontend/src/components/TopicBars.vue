<script setup lang="ts">
import { plural } from '../lib/format'
export interface TopicAccuracy { id: number; topic: string; accuracy: number; answered: number }
defineProps<{ topics: TopicAccuracy[] }>()
</script>

<template>
  <div class="card px-4 py-1">
    <div v-for="t in topics" :key="t.id" class="row-divider flex flex-col gap-1.5 py-3">
      <div class="flex justify-between gap-3 text-base">
        <span class="font-semibold">{{ t.topic }}</span>
        <span class="tabular-nums shrink-0"><span class="text-sm muted mr-2">{{ plural(t.answered, 'answer') }}</span><span class="font-bold">{{ t.accuracy }}%</span></span>
      </div>
      <div class="h-2.5 rounded-[3px] bg-bar-bg" role="presentation">
        <div
          class="h-full rounded-[3px]"
          :style="{ width: Math.max(t.accuracy, 2) + '%', background: 'var(--hl)', boxShadow: 'inset 0 0 0 1px var(--hl-edge)' }"
        />
      </div>
    </div>
  </div>
</template>
