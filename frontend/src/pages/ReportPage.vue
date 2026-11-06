<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useQuery } from '@tanstack/vue-query'
import { api } from '../api/client'
import BackButton from '../components/BackButton.vue'
import ReportSections from '../components/ReportSections.vue'
import { pct } from '../lib/format'

const route = useRoute()
const fid = computed(() => Number(route.params.id))

const { data: folders } = useQuery({ queryKey: ['folders'], queryFn: api.getFolders })
const folder = computed(() => folders.value?.find(f => f.id === fid.value))
const { data: analytics, isLoading } = useQuery({
  queryKey: ['analytics', fid],
  queryFn: () => api.getFolderAnalytics(fid.value),
})

const stats = computed(() => {
  const h = analytics.value?.history ?? []
  if (!h.length) return null
  const scores = h.map(x => pct(x.score, x.total))
  return {
    quizzes: h.length,
    average: Math.round(scores.reduce((a, b) => a + b, 0) / scores.length),
    best: Math.max(...scores),
  }
})
</script>

<template>
  <main class="page">
    <div class="flex items-center gap-3">
      <BackButton :to="`/folders/${fid}`" label="Back to notebook" />
      <div class="flex flex-col min-w-0">
        <h1 class="m-0 text-[26px] font-extrabold tracking-tight leading-tight">Report card</h1>
        <span class="text-sm muted truncate">{{ folder?.name }}</span>
      </div>
    </div>

    <p v-if="isLoading" class="hand text-2xl text-center muted mt-10">Adding up the grades…</p>

    <section v-if="stats" class="card px-[18px] pb-4 flex flex-col">
      <h2 class="card-head">So far</h2>
      <dl class="grid grid-cols-3 gap-2 m-0 pt-4">
        <div class="flex flex-col">
          <dt class="text-[13px] muted order-2">Quizzes</dt>
          <dd class="m-0 hand text-[28px] font-bold leading-none tabular-nums">{{ stats.quizzes }}</dd>
        </div>
        <div class="flex flex-col">
          <dt class="text-[13px] muted order-2">Average</dt>
          <dd class="m-0 hand text-[28px] font-bold leading-none tabular-nums">{{ stats.average }}%</dd>
        </div>
        <div class="flex flex-col">
          <dt class="text-[13px] muted order-2">Best</dt>
          <dd class="m-0 hand text-[28px] font-bold leading-none tabular-nums text-accent">{{ stats.best }}%</dd>
        </div>
      </dl>
    </section>

    <ReportSections v-if="analytics" :analytics="analytics" :folder-id="fid" />
  </main>
</template>
