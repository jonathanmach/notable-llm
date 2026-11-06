<script setup lang="ts">
export interface TopicAccuracy { topic: string; accuracy: number }
defineProps<{ topics: TopicAccuracy[] }>()
</script>

<template>
  <div class="card px-4 py-1">
    <div v-for="t in topics" :key="t.topic" class="row-divider flex flex-col gap-1.5 py-3">
      <div class="flex justify-between gap-3 text-base">
        <span class="font-semibold">{{ t.topic }}</span>
        <span class="font-bold tabular-nums">{{ t.accuracy }}%</span>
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
