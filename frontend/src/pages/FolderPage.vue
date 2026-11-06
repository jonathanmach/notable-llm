<script setup lang="ts">
import { computed, ref, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useQuery, useMutation, useQueryClient } from '@tanstack/vue-query'
import {
  Play, RotateCcw, X, PenLine, Pencil, FolderInput, FolderPlus, Trash2, ChevronRight,
} from 'lucide-vue-next'
import { api, type EphemeralBody } from '../api/client'
import BackButton from '../components/BackButton.vue'
import ActionMenu, { type MenuItem } from '../components/ActionMenu.vue'
import SwipeToDismiss from '../components/SwipeToDismiss.vue'
import ScoreChart from '../components/ScoreChart.vue'
import { TAB_COLORS, tabStyle } from '../lib/colors'
import { childFolders, descendantIds } from '../lib/tree'
import { initial, modeLabel, plural } from '../lib/format'
import { loadLastQuiz } from '../lib/lastQuiz'
import { topicStats, isWeak } from '../lib/topics'

const route = useRoute()
const router = useRouter()
const qc = useQueryClient()
const fid = computed(() => Number(route.params.id))

const { data: foldersData } = useQuery({ queryKey: ['folders'], queryFn: api.getFolders })
const folders = computed(() => foldersData.value ?? [])
const folder = computed(() => folders.value.find(f => f.id === fid.value))
const children = computed(() => childFolders(folders.value, fid.value))
const backTo = computed(() => (folder.value?.parent_id ? `/folders/${folder.value.parent_id}` : '/'))

const { data: active } = useQuery({
  queryKey: ['active-attempts', fid],
  queryFn: () => api.getActiveAttempts(fid.value),
  refetchInterval: 30_000,
})
const { data: sourcesData } = useQuery({ queryKey: ['datasources', fid], queryFn: () => api.getDataSources(fid.value) })
const sources = computed(() => sourcesData.value ?? [])
const { data: analytics } = useQuery({ queryKey: ['analytics', fid], queryFn: () => api.getFolderAnalytics(fid.value) })

const questionTotal = computed(() => sources.value.reduce((a, s) => a + (s.question_count || 0), 0))
const topics = computed(() => topicStats(analytics.value?.weak_topics))
const weakTopics = computed(() => topics.value.filter(t => isWeak(t, 60)).slice(0, 4))
const lastScore = computed(() => {
  const h = analytics.value?.history ?? []
  return h.length ? h[h.length - 1] : null
})
const lastQuiz = computed(() => loadLastQuiz(fid.value))

// ── Starting quizzes ───────────────────────────
const launchError = ref('')
const launchMut = useMutation({
  mutationFn: (body: EphemeralBody) => api.startEphemeral(fid.value, body),
  onSuccess: a => router.push(`/attempts/${a.id}`),
  onError: (e: Error) => {
    launchError.value = /no questions/i.test(e.message)
      ? 'No questions match that yet. Try a custom quiz instead.'
      : e.message
  },
})
function launch(body: EphemeralBody) {
  launchError.value = ''
  launchMut.mutate(body)
}

const abandonMut = useMutation({
  mutationFn: (id: number) => api.deleteAttempt(id),
  onSuccess: () => qc.invalidateQueries({ queryKey: ['active-attempts', fid] }),
})
// ── Notebook options ───────────────────────────
type Panel = 'rename' | 'move' | 'delete' | 'sub' | null
const panel = ref<Panel>(null)
const renameValue = ref('')
const moveTarget = ref<number | null>(null)
const subForm = ref({ name: '', color: TAB_COLORS[1] })
const panelInput = ref<HTMLInputElement | null>(null)

async function openPanel(p: Panel) {
  panel.value = p
  if (p === 'rename') renameValue.value = folder.value?.name ?? ''
  if (p === 'move') moveTarget.value = folder.value?.parent_id ?? null
  if (p === 'sub') subForm.value = { name: '', color: TAB_COLORS[(children.value.length + 1) % TAB_COLORS.length] }
  await nextTick()
  panelInput.value?.focus()
}

const menu = computed<MenuItem[]>(() => [
  { label: 'Rename', icon: Pencil, onSelect: () => openPanel('rename') },
  { label: 'Move', icon: FolderInput, onSelect: () => openPanel('move') },
  { label: 'New sub-notebook', icon: FolderPlus, onSelect: () => openPanel('sub') },
  { label: 'Delete notebook', icon: Trash2, danger: true, onSelect: () => openPanel('delete') },
])

const moveTargets = computed(() => {
  const invalid = descendantIds(folders.value, fid.value)
  return folders.value.filter(f => !invalid.has(f.id))
})

const invalidateFolders = () => qc.invalidateQueries({ queryKey: ['folders'] })
const renameMut = useMutation({
  mutationFn: () => api.updateFolder(fid.value, { name: renameValue.value.trim() }),
  onSuccess: () => { invalidateFolders(); panel.value = null },
})
const moveMut = useMutation({
  mutationFn: () => api.updateFolder(fid.value, { parent_id: moveTarget.value }),
  onSuccess: () => { invalidateFolders(); panel.value = null },
})
const deleteMut = useMutation({
  mutationFn: () => api.deleteFolder(fid.value),
  onSuccess: () => { invalidateFolders(); router.push(backTo.value) },
})
const subMut = useMutation({
  mutationFn: () => api.createFolder({ name: subForm.value.name.trim(), color: subForm.value.color, parent_id: fid.value }),
  onSuccess: () => { invalidateFolders(); panel.value = null },
})

// Source colour bars: loose sources in red, grouped ones in blue, like dividers in a binder.
const sourceBar = (groupId: number | null) => (groupId == null ? 'var(--rule)' : 'var(--accent)')
</script>

<template>
  <main class="page">
    <div class="flex justify-between">
      <BackButton :to="backTo" :label="folder?.parent_id ? 'Back to parent notebook' : 'Back to study desk'" />
      <ActionMenu :items="menu" label="Notebook options" />
    </div>

    <!-- Title card -->
    <div class="relative flex flex-col pt-3.5">
      <span v-if="folder" class="nb-tab" :style="tabStyle(folder.color)">{{ initial(folder.name) }}</span>
      <div class="card p-[18px] flex flex-col gap-2">
        <h1 class="m-0 text-[28px] font-extrabold tracking-tight leading-[1.1]">{{ folder?.name ?? '…' }}</h1>
        <p v-if="folder?.description" class="m-0 text-[15px] muted">{{ folder.description }}</p>
        <p class="m-0 text-[15px] muted">
          {{ plural(sources.length, 'source') }} · {{ plural(questionTotal, 'question') }}
          <template v-if="lastScore"> · last score {{ lastScore.score }}/{{ lastScore.total }}</template>
        </p>
      </div>
    </div>

    <!-- Option panels -->
    <form v-if="panel === 'rename'" class="card p-4 flex flex-col gap-3" @submit.prevent="renameValue.trim() && renameMut.mutate()">
      <label class="field-label m-0!" for="rename">Rename notebook</label>
      <input id="rename" ref="panelInput" v-model="renameValue" class="input" @keydown.esc="panel = null" />
      <div class="grid grid-cols-2 gap-2">
        <button type="button" class="btn btn-outline" @click="panel = null">Cancel</button>
        <button type="submit" class="btn btn-primary" :disabled="!renameValue.trim() || renameMut.isPending.value">Save</button>
      </div>
    </form>

    <form v-if="panel === 'move'" class="card p-4 flex flex-col gap-3" @submit.prevent="moveMut.mutate()">
      <label class="field-label m-0!" for="move">Move notebook into</label>
      <select id="move" v-model="moveTarget" class="input">
        <option :value="null">Nothing, keep it on the desk</option>
        <option v-for="f in moveTargets" :key="f.id" :value="f.id">{{ f.name }}</option>
      </select>
      <div class="grid grid-cols-2 gap-2">
        <button type="button" class="btn btn-outline" @click="panel = null">Cancel</button>
        <button type="submit" class="btn btn-primary" :disabled="moveMut.isPending.value">Move</button>
      </div>
    </form>

    <form v-if="panel === 'sub'" class="card p-4 flex flex-col gap-3" @submit.prevent="subForm.name.trim() && subMut.mutate()">
      <label class="field-label m-0!" for="sub">New sub-notebook</label>
      <input id="sub" ref="panelInput" v-model="subForm.name" class="input" placeholder="Name" />
      <div class="flex gap-2.5 flex-wrap" role="group" aria-label="Tab colour">
        <button
          v-for="c in TAB_COLORS" :key="c" type="button"
          class="w-11 h-11 rounded-lg border-2"
          :style="{ background: c, borderColor: subForm.color === c ? 'var(--ink)' : 'transparent' }"
          :aria-label="`Tab colour ${c}`" :aria-pressed="subForm.color === c"
          @click="subForm.color = c"
        />
      </div>
      <div class="grid grid-cols-2 gap-2">
        <button type="button" class="btn btn-outline" @click="panel = null">Cancel</button>
        <button type="submit" class="btn btn-primary" :disabled="!subForm.name.trim() || subMut.isPending.value">Add</button>
      </div>
    </form>

    <div v-if="panel === 'delete'" class="card p-4 flex flex-col gap-3" role="alertdialog" aria-labelledby="del-title">
      <h2 id="del-title" class="m-0 text-lg font-extrabold">Delete this notebook?</h2>
      <p class="m-0 text-[15px] muted">This permanently deletes the notebook with all its quizzes, sources and questions.</p>
      <div class="grid grid-cols-2 gap-2">
        <button type="button" class="btn btn-outline" @click="panel = null">Cancel</button>
        <button type="button" class="btn btn-danger" :disabled="deleteMut.isPending.value" @click="deleteMut.mutate()">
          {{ deleteMut.isPending.value ? 'Deleting…' : 'Delete' }}
        </button>
      </div>
    </div>

    <!-- In-progress quizzes (swipe left to abandon) -->
    <div v-if="active?.length" class="flex flex-col gap-2">
      <SwipeToDismiss v-for="a in active" :key="a.id" @dismiss="abandonMut.mutate(a.id)">
        <RouterLink
          :to="`/attempts/${a.id}`"
          class="flex items-center gap-3.5 px-4 py-3.5 rounded-[10px] bg-accent text-on-accent hover:text-on-accent no-underline"
        >
          <span class="flex-1 flex flex-col gap-0.5">
            <span class="text-[17px] font-bold">Pick up {{ a.quiz_name || 'the quick quiz' }}</span>
            <span class="text-sm text-on-accent-muted">{{ a.answered }} of {{ a.total }} answered, {{ modeLabel(a.mode).toLowerCase() }} mode</span>
          </span>
          <Play :size="20" fill="currentColor" />
        </RouterLink>
      </SwipeToDismiss>
      <p class="m-0 text-[13px] muted text-center">Swipe a quiz left to abandon it.</p>
    </div>

    <!-- New quiz -->
    <section class="card px-4 pb-4 flex flex-col">
      <h2 class="card-head h-[54px] text-[19px]!">New quiz</h2>

      <button
        v-if="lastQuiz" type="button" class="quick-row"
        :disabled="launchMut.isPending.value" @click="launch(lastQuiz.body)"
      >
        <span class="quick-icon bg-accent-soft text-accent"><RotateCcw :size="18" /></span>
        <span class="flex-1 flex flex-col gap-px min-w-0">
          <span class="text-base font-bold">Same as last time</span>
          <span class="text-sm muted truncate">{{ lastQuiz.summary }}</span>
        </span>
        <Play :size="18" class="text-accent" fill="currentColor" />
      </button>

      <button
        type="button" class="quick-row" :disabled="launchMut.isPending.value"
        @click="launch({ mode: 'review', wrong_only: true, count: 20 })"
      >
        <span class="quick-icon bg-red-soft text-pen-red"><X :size="18" :stroke-width="2.4" /></span>
        <span class="flex-1 flex flex-col gap-px">
          <span class="text-base font-bold">Redo my mistakes</span>
          <span class="text-sm muted">Review mode, up to 20 questions I got wrong</span>
        </span>
        <Play :size="18" class="text-accent" fill="currentColor" />
      </button>

      <button
        v-if="weakTopics.length" type="button" class="quick-row" :disabled="launchMut.isPending.value"
        @click="launch({ mode: 'practice', topics: weakTopics.map(t => t.topic), count: 10 })"
      >
        <span class="quick-icon text-[#1F2328]" style="background: #FFE75A"><PenLine :size="18" /></span>
        <span class="flex-1 flex flex-col gap-px min-w-0">
          <span class="text-base font-bold">Drill highlighted topics</span>
          <span class="text-sm muted truncate">{{ weakTopics.map(t => t.topic).join(', ') }}</span>
        </span>
        <Play :size="18" class="text-accent" fill="currentColor" />
      </button>

      <p v-if="launchError" class="m-0 mt-2 text-sm font-semibold text-pen-red" role="alert">{{ launchError }}</p>

      <RouterLink :to="`/folders/${fid}/quick-quiz`" class="btn btn-outline mt-3">Set up a custom quiz</RouterLink>
    </section>

    <!-- Sub-notebooks -->
    <section v-if="children.length" class="flex flex-col gap-3">
      <h2 class="section-title">Sub-notebooks</h2>
      <RouterLink
        v-for="c in children" :key="c.id" :to="`/folders/${c.id}`"
        class="card flex items-center gap-3 px-4 py-3 no-underline text-ink hover:text-ink"
      >
        <span class="px-2.5 py-1 rounded-md text-sm font-extrabold shadow-sm" :style="tabStyle(c.color)">{{ initial(c.name) }}</span>
        <span class="flex-1 font-semibold">{{ c.name }}</span>
        <ChevronRight :size="18" class="muted" />
      </RouterLink>
    </section>

    <!-- Score trend -->
    <ScoreChart v-if="analytics?.score_over_time.length" :points="analytics.score_over_time" />

    <!-- Highlighted topics -->
    <section v-if="topics.length" class="flex flex-col gap-3">
      <div class="flex flex-col gap-0.5">
        <h2 class="section-title">Highlighted topics</h2>
        <span class="text-sm muted">Accuracy so far. The highlight grows as you improve.</span>
      </div>
      <div class="card px-4 py-1.5">
        <div v-for="t in topics.slice(0, 6)" :key="t.topic" class="row-divider flex justify-between items-center gap-3 min-h-[46px] py-1">
          <span class="relative text-base font-semibold">
            <span
              class="absolute -left-1 bottom-px h-[11px] rounded-[3px] bg-hl"
              :style="{ width: `min(calc(${t.accuracy + 8}% ), calc(100% + 8px))` }"
              aria-hidden="true"
            />
            <span class="relative">{{ t.topic }}</span>
          </span>
          <span class="flex flex-col items-end shrink-0">
            <span class="text-[15px] font-bold tabular-nums">{{ t.accuracy }}%</span>
            <span class="text-xs muted tabular-nums">{{ plural(t.answered, 'answer') }}</span>
          </span>
        </div>
      </div>
    </section>

    <!-- Sources -->
    <section class="flex flex-col gap-3">
      <div class="flex justify-between items-center">
        <h2 class="section-title">Dividers</h2>
        <RouterLink :to="`/folders/${fid}/datasources?import=1`" class="btn-sm inline-flex items-center no-underline">Import source</RouterLink>
      </div>
      <p v-if="!sources.length" class="m-0 text-[15px] muted">No sources yet. Import a JSON question bank to start.</p>
      <div class="flex flex-col gap-1.5">
        <div v-for="s in sources.slice(0, 5)" :key="s.id" class="card flex items-center gap-3 px-3.5 py-3">
          <span class="w-1.5 h-7 rounded-[3px] shrink-0" :style="{ background: sourceBar(s.data_source_folder_id) }" />
          <span class="flex-1 text-[15px] font-semibold min-w-0 truncate">{{ s.name }}</span>
          <span class="text-sm muted tabular-nums">{{ s.question_count }} cards</span>
        </div>
        <RouterLink v-if="sources.length" :to="`/folders/${fid}/datasources`" class="btn-text self-center no-underline">
          {{ sources.length > 5 ? `Show all ${sources.length}` : 'Manage sources' }}
        </RouterLink>
      </div>
    </section>

    <RouterLink :to="`/folders/${fid}/report`" class="btn btn-outline">Report card and history</RouterLink>
  </main>
</template>

<style scoped>
.quick-row {
  min-height: 64px;
  display: flex;
  align-items: center;
  gap: 12px;
  border: none;
  border-bottom: 1px solid var(--hair);
  background: transparent;
  color: var(--ink);
  text-align: left;
  padding: 6px 0;
  width: 100%;
}
.quick-row:disabled { opacity: 0.6; }
.quick-row:hover:not(:disabled) .quick-icon { transform: scale(1.05); }
.quick-icon {
  width: 36px;
  height: 36px;
  flex-shrink: 0;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: transform 0.15s;
}
</style>
