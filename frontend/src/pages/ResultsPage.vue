<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useQuery, useMutation } from '@tanstack/vue-query'
import { RotateCcw, ChevronDown } from 'lucide-vue-next'
import { api } from '../api/client'
import BackButton from '../components/BackButton.vue'
import ReportSections from '../components/ReportSections.vue'
import FormattedText from '../components/FormattedText.vue'
import { fmtDay, fmtTime, modeLabel, pct, plural } from '../lib/format'

const route = useRoute()
const router = useRouter()
const attemptId = computed(() => Number(route.params.id))

const { data, isLoading } = useQuery({
  queryKey: ['attempt', attemptId],
  queryFn: () => api.getAttempt(attemptId.value),
})
const attempt = computed(() => data.value?.attempt)
const fid = computed(() => attempt.value?.folder_id ?? 0)

const { data: folders } = useQuery({ queryKey: ['folders'], queryFn: api.getFolders })
const folder = computed(() => folders.value?.find(f => f.id === fid.value))
const { data: analytics } = useQuery({
  queryKey: ['analytics', fid],
  queryFn: () => api.getFolderAnalytics(fid.value),
  enabled: computed(() => fid.value > 0),
})

const title = computed(() =>
  analytics.value?.history.find(h => h.attempt_id === attemptId.value)?.quiz_name || 'Quick quiz',
)
const score = computed(() => attempt.value?.score ?? 0)
const total = computed(() => attempt.value?.total ?? 0)
const percent = computed(() => pct(score.value, total.value))

const missed = computed(() => {
  if (!data.value) return []
  const byQ = new Map(data.value.responses.map(r => [r.question_id, r]))
  return data.value.questions.filter(q => !byQ.get(q.id)?.is_correct)
})

const comment = computed(() => {
  const counts = new Map<string, number>()
  for (const q of missed.value) if (q.topic) counts.set(q.topic, (counts.get(q.topic) ?? 0) + 1)
  const worst = [...counts.entries()].sort((a, b) => b[1] - a[1])[0]?.[0]
  if (percent.value === 100) return 'Perfect card. Nothing to redo.'
  if (percent.value >= 90) return worst ? `Excellent. Just a look at ${worst}.` : 'Excellent work.'
  if (percent.value >= 70) return worst ? `Solid. ${worst} needs another pass.` : 'Solid work.'
  return worst ? `Keep at it. Start with ${worst}.` : 'Keep at it. Redo the misses.'
})

const redoMut = useMutation({
  mutationFn: () => api.startEphemeral(fid.value, { mode: 'review', question_ids: missed.value.map(q => q.id) }),
  onSuccess: a => router.push(`/attempts/${a.id}`),
})
const retakeMut = useMutation({
  mutationFn: (quizId: number) => api.retakeQuiz(quizId),
  onSuccess: a => router.push(`/attempts/${a.id}`),
})

const showMissed = ref(false)
const correctChoice = (qid: number) => data.value?.questions.find(q => q.id === qid)?.choices.find(c => c.is_correct)
</script>

<template>
  <main class="page">
    <div class="flex items-center gap-3">
      <BackButton :to="fid ? `/folders/${fid}` : '/'" label="Back to notebook" />
      <span class="text-[15px] muted truncate">{{ folder?.name }}</span>
    </div>

    <p v-if="isLoading" class="hand text-2xl text-center muted mt-10">Marking your card…</p>

    <div v-else-if="attempt && !attempt.completed_at" class="card p-5 flex flex-col gap-3">
      <p class="hand text-2xl m-0">This quiz isn't finished yet.</p>
      <RouterLink :to="`/attempts/${attempt.id}`" class="btn btn-primary">Pick it back up</RouterLink>
    </div>

    <template v-else-if="attempt">
      <section class="card card-lift px-[18px] pb-5 flex flex-col">
        <div class="card-head h-[54px]">
          <h1 class="m-0 text-xl font-extrabold truncate">{{ title }}</h1>
          <span class="text-sm font-normal muted shrink-0">{{ fmtDay(attempt.completed_at!) }}, {{ fmtTime(attempt.completed_at!) }}</span>
        </div>
        <div class="flex items-center gap-[18px] pt-[18px]">
          <div class="relative w-[120px] h-24 shrink-0 flex items-center justify-center">
            <svg width="120" height="96" viewBox="0 0 120 96" class="absolute inset-0" aria-hidden="true">
              <path d="M70 8C34 4 8 22 10 50c2 26 34 40 66 36 28-4 38-22 34-42C106 20 84 6 52 12" fill="none" stroke="var(--rule)" stroke-width="3" stroke-linecap="round" />
            </svg>
            <span class="relative hand text-[44px] font-bold leading-none tabular-nums" :style="{ color: percent >= 70 ? 'var(--accent)' : 'var(--pen-red)' }">
              {{ score }}/{{ total }}
            </span>
          </div>
          <div class="flex flex-col gap-1 min-w-0">
            <p class="m-0 hand text-xl leading-tight" :style="{ color: percent >= 70 ? 'var(--accent)' : 'var(--pen-red)' }">{{ comment }}</p>
            <span class="text-sm muted">{{ percent }}% · {{ modeLabel(attempt.mode) }} mode</span>
          </div>
        </div>
        <div class="grid grid-cols-2 gap-2 mt-[18px]">
          <button
            v-if="missed.length" type="button" class="btn btn-outline min-h-[50px] text-[15px]"
            :disabled="redoMut.isPending.value" @click="redoMut.mutate()"
          >Redo {{ plural(missed.length, 'miss', 'misses') }}</button>
          <RouterLink v-else :to="`/folders/${fid}`" class="btn btn-outline min-h-[50px] text-[15px]">Back to notebook</RouterLink>
          <RouterLink :to="`/folders/${fid}/quick-quiz`" class="btn btn-primary min-h-[50px] text-[15px]">New quiz</RouterLink>
        </div>
        <button
          v-if="attempt.quiz_id" type="button" class="btn-text self-center mt-2"
          :disabled="retakeMut.isPending.value" @click="retakeMut.mutate(attempt.quiz_id!)"
        >
          <RotateCcw :size="16" /> Retake this quiz, shuffled
        </button>
      </section>

      <section v-if="missed.length" class="flex flex-col gap-3">
        <button
          type="button" class="flex items-center justify-between w-full border-0 bg-transparent p-0 min-h-11 text-left"
          :aria-expanded="showMissed" @click="showMissed = !showMissed"
        >
          <h2 class="section-title">Missed this time</h2>
          <span class="flex items-center gap-1 text-[15px] font-bold text-accent">
            {{ missed.length }} <ChevronDown :size="18" class="transition-transform" :class="{ 'rotate-180': showMissed }" />
          </span>
        </button>
        <div v-if="showMissed" class="card px-4 py-1">
          <div v-for="q in missed" :key="q.id" class="row-divider py-3 flex flex-col gap-1.5">
            <FormattedText :text="q.content" class="text-[15px] leading-snug" />
            <p class="m-0 text-[15px] font-bold flex gap-2">
              <span class="text-pen-green shrink-0">{{ correctChoice(q.id)?.label }}.</span>
              <span class="bg-mint px-1 rounded-[3px]">{{ correctChoice(q.id)?.content }}</span>
            </p>
          </div>
        </div>
      </section>

      <ReportSections v-if="analytics" :analytics="analytics" :folder-id="fid" />
    </template>
  </main>
</template>
