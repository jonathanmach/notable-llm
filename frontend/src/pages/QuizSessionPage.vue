<script setup lang="ts">
import { computed, ref, watch, onMounted, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useQuery, useMutation, useQueryClient } from '@tanstack/vue-query'
import { Flag, Check, X, ChevronLeft } from 'lucide-vue-next'
import { api, type AttemptDetail, type Choice } from '../api/client'
import BackButton from '../components/BackButton.vue'
import FormattedText from '../components/FormattedText.vue'
import { useSwipe } from '../composables/useSwipe'
import { modeLabel } from '../lib/format'
import { topicNames } from '../lib/topics'

const route = useRoute()
const router = useRouter()
const qc = useQueryClient()
const attemptId = computed(() => Number(route.params.id))
const key = computed(() => ['attempt', attemptId.value])

const { data, isLoading, error } = useQuery({
  queryKey: ['attempt', attemptId],
  queryFn: () => api.getAttempt(attemptId.value),
})

const currentIdx = ref(0)
const pendingChoice = ref<number | null>(null)

const questions = computed(() => data.value?.questions ?? [])
const responses = computed(() => new Map((data.value?.responses ?? []).map(r => [r.question_id, r])))
const flagged = computed(() => new Set((data.value?.flagged ?? []).map(f => f.question_id)))

// Jump to the first unanswered card when the attempt first loads.
watch(() => data.value?.attempt.id, id => {
  if (id === undefined || !data.value) return
  const first = data.value.questions.findIndex(q => !responses.value.has(q.id))
  currentIdx.value = first === -1 ? data.value.questions.length - 1 : first
}, { immediate: true })

const q = computed(() => questions.value[currentIdx.value])
const topic = computed(() => {
  const t = q.value?.topic
  return t && topicNames(t.name, t.parent?.name, t.has_subtopics)
})
const response = computed(() => (q.value ? responses.value.get(q.value.id) : undefined))
const answered = computed(() => !!response.value)
const isFlagged = computed(() => (q.value ? flagged.value.has(q.value.id) : false))
const mode = computed(() => data.value?.attempt.mode ?? 'practice')
const isPractice = computed(() => mode.value === 'practice' || mode.value === 'review')
const revealed = computed(() => isPractice.value && answered.value)
const answeredCount = computed(() => responses.value.size)
const correctCount = computed(() => [...responses.value.values()].filter(r => r.is_correct).length)
const total = computed(() => questions.value.length)
const isLast = computed(() => currentIdx.value === total.value - 1)
const allAnswered = computed(() => total.value > 0 && answeredCount.value === total.value)
// Long explanations sit straight and full width; the tilt only suits a short note.
const longNote = computed(() => (q.value?.explanation.length ?? 0) > 280)
const folderLink = computed(() => (data.value ? `/folders/${data.value.attempt.folder_id}` : '/'))

type ChoiceState = 'idle' | 'chosen' | 'correct' | 'wrong' | 'dim'
const isChosen = (c: Choice) => response.value?.choice_id === c.id || pendingChoice.value === c.id
function stateOf(c: Choice): ChoiceState {
  const chosen = isChosen(c)
  if (revealed.value) {
    if (c.is_correct) return 'correct'
    return chosen ? 'wrong' : 'dim'
  }
  return chosen ? 'chosen' : 'idle'
}

const submitMut = useMutation({
  mutationFn: (v: { questionId: number; choiceId: number }) =>
    api.submitResponse(attemptId.value, { question_id: v.questionId, choice_id: v.choiceId }),
  onSuccess: async () => {
    await qc.invalidateQueries({ queryKey: key.value })
    pendingChoice.value = null
  },
  onError: () => { pendingChoice.value = null },
})

function choose(c: Choice) {
  if (!q.value || answered.value || submitMut.isPending.value) return
  pendingChoice.value = c.id
  submitMut.mutate({ questionId: q.value.id, choiceId: c.id })
}

const flagMut = useMutation({
  mutationFn: async (v: { questionId: number; flagged: boolean }) => {
    if (v.flagged) await api.unflagQuestion(attemptId.value, v.questionId)
    else await api.flagQuestion(attemptId.value, v.questionId)
  },
  onMutate: async v => {
    await qc.cancelQueries({ queryKey: key.value })
    const prev = qc.getQueryData<AttemptDetail>(key.value)
    if (prev) {
      const next = v.flagged
        ? prev.flagged.filter(f => f.question_id !== v.questionId)
        : [...prev.flagged, { id: -1, attempt_id: attemptId.value, question_id: v.questionId, note: '', created_at: new Date().toISOString() }]
      qc.setQueryData<AttemptDetail>(key.value, { ...prev, flagged: next })
    }
    return { prev }
  },
  onError: (_e, _v, ctx) => { if (ctx?.prev) qc.setQueryData(key.value, ctx.prev) },
  onSettled: () => qc.invalidateQueries({ queryKey: key.value }),
})

const completeMut = useMutation({
  mutationFn: () => api.completeAttempt(attemptId.value),
  onSuccess: () => {
    qc.invalidateQueries({ queryKey: ['active-attempts'] })
    qc.invalidateQueries({ queryKey: ['analytics'] })
    qc.invalidateQueries({ queryKey: key.value })
    router.replace(`/attempts/${attemptId.value}/results`)
  },
})

const direction = ref<'next' | 'prev'>('next')
function go(i: number) {
  if (i < 0 || i >= total.value || i === currentIdx.value) return
  direction.value = i > currentIdx.value ? 'next' : 'prev'
  currentIdx.value = i
}
function next() {
  if (!isLast.value) return go(currentIdx.value + 1)
  if (allAnswered.value) return completeMut.mutate()
  // Last card but some were skipped: go back to the first one left.
  const first = questions.value.findIndex(x => !responses.value.has(x.id))
  if (first !== -1) go(first)
}

const primaryLabel = computed(() => {
  if (completeMut.isPending.value) return 'Saving…'
  if (!isLast.value) return answered.value ? 'Next card' : 'Skip for now'
  if (allAnswered.value) return 'Finish'
  return answered.value ? 'Back to skipped cards' : 'Skip for now'
})
const primaryDisabled = computed(() =>
  completeMut.isPending.value || (isLast.value && !answered.value && answeredCount.value === total.value - 1),
)

const swipe = useSwipe({
  onLeft: () => { if (!isLast.value) go(currentIdx.value + 1) },
  onRight: () => go(currentIdx.value - 1),
})

function onKey(e: KeyboardEvent) {
  const t = e.target as HTMLElement | null
  if (t && (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA' || t.isContentEditable)) return
  if (e.metaKey || e.ctrlKey || e.altKey || !q.value) return
  const k = e.key.toLowerCase()
  const idx = /^[1-6]$/.test(k) ? Number(k) - 1 : /^[a-f]$/.test(k) ? k.charCodeAt(0) - 97 : -1
  if (idx >= 0 && q.value.choices[idx]) { choose(q.value.choices[idx]); return }
  if (e.key === 'ArrowRight') go(currentIdx.value + 1)
  else if (e.key === 'ArrowLeft') go(currentIdx.value - 1)
  else if (e.key === 'Enter' && answered.value && !primaryDisabled.value) next()
}
onMounted(() => window.addEventListener('keydown', onKey))
onBeforeUnmount(() => window.removeEventListener('keydown', onKey))
</script>

<template>
  <main class="page gap-[18px]! min-h-svh" v-on="swipe">
    <p v-if="isLoading" class="hand text-2xl text-center muted mt-16">Shuffling the cards…</p>
    <div v-else-if="error || !q" class="flex flex-col items-center gap-4 mt-16 text-center">
      <p class="hand text-2xl m-0">This quiz couldn't be loaded.</p>
      <RouterLink to="/" class="btn btn-outline">Back to the desk</RouterLink>
    </div>

    <template v-else>
      <div class="flex items-center gap-3">
        <BackButton :to="folderLink" label="Pause and exit" close />
        <div class="flex-1 flex flex-col gap-1.5">
          <div class="flex justify-between text-sm muted tabular-nums">
            <span>Card {{ currentIdx + 1 }} of {{ total }}</span>
            <span>
              {{ modeLabel(mode) }}<template v-if="isPractice && answeredCount"> · {{ correctCount }}/{{ answeredCount }} right</template>
            </span>
          </div>
          <div
            class="h-1 rounded-full bg-line" role="progressbar"
            :aria-valuenow="answeredCount" aria-valuemin="0" :aria-valuemax="total"
            :aria-label="`${answeredCount} of ${total} answered`"
          >
            <div class="h-full rounded-full bg-ink transition-[width] duration-300" :style="{ width: (answeredCount / total) * 100 + '%' }" />
          </div>
        </div>
      </div>

      <Transition :name="direction === 'next' ? 'deal-next' : 'deal-prev'" mode="out-in">
        <div :key="q.id" class="flex flex-col gap-[18px]">
          <span v-if="topic?.area" class="text-sm muted -mb-3">{{ topic.area }}</span>
          <section class="card card-stack-sm ruled-40 px-[18px] pb-3.5 flex flex-col">
            <div class="h-[50px] border-b-2 border-rule flex items-center justify-between gap-3">
              <span v-if="topic" class="text-sm font-bold px-2.5 py-[3px] rounded-md text-[#1F2328]" style="background: #FFE75A">{{ topic.name }}</span>
              <span v-else class="text-sm font-semibold muted">Card {{ currentIdx + 1 }}</span>
              <button
                type="button" class="icon-btn-bare -mr-2.5" :class="{ 'text-rule!': isFlagged }"
                :aria-label="isFlagged ? 'Remove flag' : 'Flag this card for later'" :aria-pressed="isFlagged"
                @click="flagMut.mutate({ questionId: q.id, flagged: isFlagged })"
              >
                <Flag :size="20" :fill="isFlagged ? 'currentColor' : 'none'" />
              </button>
            </div>
            <h1 class="m-0 pt-1.5 text-[17px] font-semibold leading-7">
              <FormattedText :text="q.content" inline />
            </h1>
            <div class="flex flex-col mt-2" role="group" aria-label="Answers">
              <button
                v-for="c in q.choices" :key="c.id" type="button"
                class="choice" :class="`is-${stateOf(c)}`"
                :disabled="answered || submitMut.isPending.value"
                :aria-pressed="isChosen(c)"
                @click="choose(c)"
              >
                <span class="w-[18px] shrink-0 flex justify-center pt-[3px]">
                  <Check v-if="stateOf(c) === 'correct'" :size="18" :stroke-width="3" class="text-pen-green" aria-label="Correct answer" />
                  <X v-else-if="stateOf(c) === 'wrong'" :size="18" :stroke-width="3" class="text-pen-red" aria-label="Wrong" />
                  <span v-else class="font-bold">{{ c.label }}</span>
                </span>
                <span class="flex flex-col min-w-0">
                  <span class="choice-text"><FormattedText :text="c.content" inline /></span>
                  <span v-if="stateOf(c) === 'wrong'" class="hand text-[17px] text-pen-red leading-tight">your pick</span>
                </span>
              </button>
            </div>
          </section>

          <aside
            v-if="revealed && q.explanation"
            class="sticky-note px-4 py-3.5 flex flex-col gap-1 [overflow-wrap:anywhere]"
            :class="longNote ? 'w-full' : 'self-end w-[min(320px,100%)] rotate-[1.2deg]'"
          >
            <span class="hand text-[19px] font-bold">{{ response?.is_correct ? 'Got it! Why:' : 'Why' }}</span>
            <FormattedText :text="q.explanation" class="text-[15px] leading-[1.45]" />
          </aside>
          <p v-else-if="revealed" class="hand text-xl self-end m-0" :class="response?.is_correct ? 'text-pen-green' : 'text-pen-red'">
            {{ response?.is_correct ? 'Got it!' : 'Not this time.' }}
          </p>
          <p v-else-if="answered" class="hand text-lg muted self-end m-0">answer noted, results at the end</p>
        </div>
      </Transition>

      <div class="mt-auto flex gap-2.5 sticky bottom-0 -mx-5 px-5 pt-3 pb-3 bg-desk/95 backdrop-blur-sm">
        <button type="button" class="icon-btn h-[54px]! w-[54px]!" aria-label="Previous card" :disabled="currentIdx === 0" @click="go(currentIdx - 1)">
          <ChevronLeft :size="22" />
        </button>
        <button
          type="button" class="btn flex-1 min-h-[54px] text-[17px]"
          :class="answered || (isLast && allAnswered) ? 'btn-primary' : 'btn-outline'"
          :disabled="primaryDisabled" @click="next"
        >{{ primaryLabel }}</button>
      </div>
    </template>
  </main>
</template>

<style scoped>
.card-stack-sm {
  box-shadow: 0 1px 0 var(--line), 4px 4px 0 -1px var(--card), 4px 4px 0 0 var(--line), 0 12px 26px var(--shadow);
}
.ruled-40 {
  background-image: repeating-linear-gradient(to bottom, transparent 0, transparent 27px, var(--ruled) 27px, var(--ruled) 28px);
  background-position: 0 50px;
}
.choice {
  min-height: 52px;
  padding: 10px 0;
  border: none;
  border-top: 1px solid var(--hair);
  background: var(--card);
  color: var(--ink);
  font-size: 16px;
  line-height: 1.4;
  text-align: left;
  display: flex;
  gap: 12px;
  align-items: flex-start;
}
.choice:not(:disabled):hover .choice-text { background: var(--accent-soft); border-radius: 3px; }
.choice:disabled { cursor: default; }
.choice-text { padding: 2px 4px; margin-left: -4px; border-radius: 3px; box-decoration-break: clone; -webkit-box-decoration-break: clone; }
.is-chosen { font-weight: 700; }
.is-chosen .choice-text { background: var(--hl); }
.is-correct { font-weight: 700; }
.is-correct .choice-text { background: var(--mint); }
.is-wrong .choice-text {
  text-decoration: line-through;
  text-decoration-color: var(--pen-red);
  text-decoration-thickness: 2px;
}
.is-dim { color: var(--muted); }

.deal-next-enter-active, .deal-next-leave-active,
.deal-prev-enter-active, .deal-prev-leave-active { transition: transform 0.16s ease, opacity 0.16s ease; }
.deal-next-enter-from { transform: translateX(24px) rotate(0.6deg); opacity: 0; }
.deal-next-leave-to { transform: translateX(-24px) rotate(-0.6deg); opacity: 0; }
.deal-prev-enter-from { transform: translateX(-24px); opacity: 0; }
.deal-prev-leave-to { transform: translateX(24px); opacity: 0; }
@media (prefers-reduced-motion: reduce) {
  .deal-next-enter-active, .deal-next-leave-active,
  .deal-prev-enter-active, .deal-prev-leave-active { transition: none; }
}
</style>
