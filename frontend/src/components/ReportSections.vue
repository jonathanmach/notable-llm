<script setup lang="ts">
import { computed } from 'vue'
import type { FolderAnalytics } from '../api/client'
import ScoreChart from './ScoreChart.vue'
import TopicBars from './TopicBars.vue'
import HistoryList from './HistoryList.vue'
import { plural } from '../lib/format'

const props = defineProps<{ analytics: FolderAnalytics; folderId: number }>()

const topics = computed(() =>
  props.analytics.weak_topics
    .map(t => ({ topic: t.topic, accuracy: Math.round(100 - t.wrong_pct) }))
    .sort((a, b) => a.accuracy - b.accuracy)
    .slice(0, 8),
)
const due = computed(() => props.analytics.due_for_review)
</script>

<template>
  <ScoreChart v-if="analytics.score_over_time.length" :points="analytics.score_over_time" />

  <section v-if="topics.length" class="flex flex-col gap-3">
    <div class="flex flex-col gap-0.5">
      <h2 class="section-title">Topics to review</h2>
      <span class="text-sm muted">Accuracy across this notebook, weakest first</span>
    </div>
    <TopicBars :topics="topics" />
  </section>

  <aside v-if="due.length" class="sticky-note p-4 flex flex-col gap-2 rotate-[0.6deg]">
    <div class="flex items-center justify-between gap-3">
      <span class="hand text-xl font-bold">Due for review</span>
      <span class="text-sm font-semibold">{{ plural(due.length, 'card') }}</span>
    </div>
    <p class="m-0 text-[15px] leading-snug">Missed at least twice and not answered right in the last week.</p>
    <ul class="m-0 pl-5 text-[15px] leading-snug space-y-1">
      <li v-for="q in due.slice(0, 4)" :key="q.id" class="line-clamp-2">{{ q.content }}</li>
    </ul>
    <RouterLink :to="`/folders/${folderId}/quick-quiz?wrongOnly=true`" class="btn btn-outline mt-1">Redo my mistakes</RouterLink>
  </aside>

  <section v-if="analytics.history.length" class="flex flex-col gap-3">
    <h2 class="section-title">Past quizzes</h2>
    <HistoryList :history="analytics.history" />
  </section>

  <p v-if="!analytics.history.length" class="hand text-xl muted text-center my-6">
    No finished quizzes yet. Your report card fills in as you go.
  </p>
</template>
