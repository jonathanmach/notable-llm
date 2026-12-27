<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useQuery, useMutation } from '@tanstack/vue-query'
import { Search, ChevronRight, Folder as FolderIcon, X } from 'lucide-vue-next'
import { api, type EphemeralBody } from '../api/client'
import BackButton from '../components/BackButton.vue'
import CheckMark from '../components/CheckMark.vue'
import ToggleRow from '../components/ToggleRow.vue'
import HandCircle from '../components/HandCircle.vue'
import { buildSourceTree, groupLeafIds, type SourceGroup } from '../lib/tree'
import { plural } from '../lib/format'
import { saveLastQuiz } from '../lib/lastQuiz'
import { buildTopicTree, topicStats, isWeak, type TopicNode } from '../lib/topics'

const route = useRoute()
const router = useRouter()
const fid = computed(() => Number(route.params.id))

const { data: foldersData } = useQuery({ queryKey: ['folders'], queryFn: api.getFolders })
const folder = computed(() => foldersData.value?.find(f => f.id === fid.value))
const { data: sourcesData } = useQuery({ queryKey: ['datasources', fid], queryFn: () => api.getDataSources(fid.value) })
const { data: groupsData } = useQuery({ queryKey: ['datasource-folders', fid], queryFn: () => api.getDataSourceFolders(fid.value) })
const { data: analytics } = useQuery({ queryKey: ['analytics', fid], queryFn: () => api.getFolderAnalytics(fid.value) })

const sources = computed(() => sourcesData.value ?? [])
const tree = computed(() => buildSourceTree(groupsData.value ?? [], sources.value))

// ── Mode ───────────────────────────────────────
const MODES = [
  { id: 'practice', name: 'Practice', desc: 'See the answer and why after each question' },
  { id: 'exam', name: 'Exam', desc: 'No feedback until the end, like the real thing' },
]
const mode = ref('practice')

// ── Sources: everything is in until you take it out ─────────
const off = ref(new Set<number>())
const collapsed = ref(new Set<number>())
const allLeafIds = computed(() => sources.value.map(s => s.id))
const includedIds = computed(() => allLeafIds.value.filter(id => !off.value.has(id)))

function groupState(g: SourceGroup): 'on' | 'off' | 'partial' {
  const ids = groupLeafIds(g)
  const on = ids.filter(id => !off.value.has(id)).length
  if (!ids.length || on === 0) return 'off'
  return on === ids.length ? 'on' : 'partial'
}
function toggleGroup(g: SourceGroup) {
  const next = new Set(off.value)
  const ids = groupLeafIds(g)
  if (groupState(g) === 'on') ids.forEach(id => next.add(id))
  else ids.forEach(id => next.delete(id))
  off.value = next
}
function toggleLeaf(id: number) {
  const next = new Set(off.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  off.value = next
}
function toggleCollapsed(id: number) {
  const next = new Set(collapsed.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  collapsed.value = next
}
function toggleAllSources() {
  off.value = off.value.size ? new Set() : new Set(allLeafIds.value)
}

type Row =
  | { kind: 'group'; g: SourceGroup; depth: number }
  | { kind: 'leaf'; id: number; name: string; count: number; depth: number }
const rows = computed<Row[]>(() => {
  const out: Row[] = []
  const walk = (g: SourceGroup) => {
    out.push({ kind: 'group', g, depth: g.depth })
    if (collapsed.value.has(g.folder.id)) return
    g.children.forEach(walk)
    g.leaves.forEach(l => out.push({ kind: 'leaf', id: l.id, name: l.name, count: l.question_count, depth: g.depth + 1 }))
  }
  tree.value.groups.forEach(walk)
  tree.value.leaves.forEach(l => out.push({ kind: 'leaf', id: l.id, name: l.name, count: l.question_count, depth: 0 }))
  return out
})
function groupMeta(g: SourceGroup) {
  const ids = groupLeafIds(g)
  const on = ids.filter(id => !off.value.has(id)).length
  return on === ids.length ? `All ${ids.length} selected` : `${on} of ${ids.length} selected`
}

// undefined = whole notebook, no source filter
const datasourcesForApi = computed(() => (off.value.size ? includedIds.value : undefined))

// ── Topics: none picked means every topic is in ─────────────
const includedKey = computed(() => includedIds.value.join(','))
const { data: topicList } = useQuery({
  queryKey: ['topics', includedKey],
  queryFn: () => api.getTopics(includedIds.value),
  enabled: computed(() => includedIds.value.length > 0),
})
const topicTree = computed(() => buildTopicTree(topicList.value ?? [], analytics.value?.weak_topics))
const topicIds = computed(() => topicTree.value.flatMap(n => n.ids))
const picked = ref(new Set<number>())
const pickedValid = computed(() => topicIds.value.filter(id => picked.value.has(id)))
const expanded = ref(new Set<number>())
const topicQuery = ref('')
const WEAK = 50

function topicState(n: TopicNode): 'on' | 'off' | 'partial' {
  const on = n.ids.filter(id => picked.value.has(id)).length
  if (on === 0) return 'off'
  return on === n.ids.length ? 'on' : 'partial'
}
function toggleTopic(n: TopicNode) {
  if (topicState(n) === 'on') unpick(n.ids)
  else picked.value = new Set([...picked.value, ...n.ids])
}
function unpick(ids: number[]) {
  picked.value = new Set([...picked.value].filter(id => !ids.includes(id)))
}
function toggleExpanded(id: number) {
  const next = new Set(expanded.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  expanded.value = next
}
function topicMeta(n: TopicNode) {
  const on = n.ids.filter(id => picked.value.has(id)).length
  if (!on || !n.children.length) return plural(n.count, 'question')
  return on === n.ids.length ? `All ${n.ids.length} selected` : `${on} of ${n.ids.length} selected`
}

// Searching opens every topic that has a match under it.
const topicRows = computed<TopicNode[]>(() => {
  const needle = topicQuery.value.trim().toLowerCase()
  const matches = (n: TopicNode) => n.name.toLowerCase().includes(needle)
  const matchesInside = (n: TopicNode): boolean => n.children.some(c => matches(c) || matchesInside(c))
  const walk = (nodes: TopicNode[], parentMatches: boolean): TopicNode[] => nodes.flatMap(n => {
    const match = parentMatches || matches(n)
    if (!match && !matchesInside(n)) return []
    return needle || expanded.value.has(n.id) ? [n, ...walk(n.children, match)] : [n]
  })
  return walk(topicTree.value, false)
})

// What's picked, with a topic whose whole branch is in shown once.
const chips = computed(() => {
  const walk = (nodes: TopicNode[]): Array<{ label: string; ids: number[] }> => nodes.flatMap(n => {
    if (topicState(n) === 'on') return [{ label: n.label, ids: n.ids }]
    const own = pickedValid.value.includes(n.id) ? [{ label: n.label, ids: [n.id] }] : []
    return [...own, ...walk(n.children)]
  })
  return walk(topicTree.value)
})
const weakIds = computed(() =>
  topicStats(analytics.value?.weak_topics).filter(s => isWeak(s, WEAK) && topicIds.value.includes(s.id)).map(s => s.id),
)

// ── Questions & filters ────────────────────────
const COUNTS: Array<{ label: string; value: number }> = [10, 20, 30, 40, 50].map(n => ({ label: String(n), value: n }))
COUNTS.push({ label: 'All', value: -1 })
const count = ref(10)
const wrongOnly = ref(route.query.wrongOnly === 'true')
const flaggedOnly = ref(false)
const combinator = ref<'and' | 'or'>('and')
const combinatorForApi = computed(() => (wrongOnly.value && flaggedOnly.value ? combinator.value : undefined))

// ── Summary & submit ───────────────────────────
const sourceCount = computed(() => includedIds.value.length)
const topicPart = computed(() =>
  chips.value.length === 0 ? 'across all topics'
    : chips.value.length === 1 ? `on ${chips.value[0].label}`
    : `across ${chips.value.length} topics`,
)
const summary = computed(() => {
  const m = mode.value
  const parts = [count.value === -1 ? 'Every matching question' : `${count.value} questions`, `in ${m} mode`, topicPart.value]
  parts.push(off.value.size ? `from ${plural(sourceCount.value, 'source')}` : 'from every source')
  if (wrongOnly.value && flaggedOnly.value && combinator.value === 'or') parts.push('mistakes or flagged')
  else {
    if (wrongOnly.value) parts.push('mistakes only')
    if (flaggedOnly.value) parts.push('flagged only')
  }
  return parts.join(', ') + '.'
})
const shortSummary = computed(() => {
  const parts = [m(mode.value), count.value === -1 ? 'all questions' : `${count.value} questions`]
  parts.push(pickedValid.value.length ? topicPart.value.replace(/^across |^on /, '') : off.value.size ? plural(sourceCount.value, 'source') : 'all sources')
  if (wrongOnly.value) parts.push('mistakes')
  if (flaggedOnly.value) parts.push('flagged')
  return parts.join(', ')
})
function m(s: string) { return s[0].toUpperCase() + s.slice(1) }

const blocker = computed(() => {
  if (!sources.value.length) return 'This notebook has no sources yet. Import one first.'
  if (!includedIds.value.length) return 'Pick at least one source to start.'
  return ''
})

const submitError = ref('')
const startMut = useMutation({
  mutationFn: (body: EphemeralBody) => api.startEphemeral(fid.value, body),
  onSuccess: (a, body) => {
    saveLastQuiz(fid.value, { body, summary: shortSummary.value })
    router.push(`/attempts/${a.id}`)
  },
  onError: (e: Error) => {
    submitError.value = /no questions/i.test(e.message) ? 'No questions match these settings. Loosen a filter and try again.' : e.message
  },
})
const pending = computed(() => startMut.isPending.value)

function submit() {
  submitError.value = ''
  if (blocker.value) return
  startMut.mutate({
    mode: mode.value,
    count: count.value,
    datasources: datasourcesForApi.value,
    topics: pickedValid.value.length ? pickedValid.value : undefined,
    wrong_only: wrongOnly.value,
    flagged_only: flaggedOnly.value,
    filter_combinator: combinatorForApi.value,
  })
}
</script>

<template>
  <main class="page gap-[18px]!">
    <div class="flex items-center gap-3">
      <BackButton :to="`/folders/${fid}`" label="Back to notebook" />
      <div class="flex flex-col min-w-0">
        <h1 class="m-0 text-[26px] font-extrabold tracking-tight leading-tight">New quiz</h1>
        <span class="text-sm muted truncate">{{ folder?.name }}</span>
      </div>
    </div>

    <!-- Mode -->
    <section class="card px-4 pb-4 flex flex-col">
      <h2 class="card-head">Mode</h2>
      <div class="grid grid-cols-2 gap-2.5 pt-3.5">
        <button
          v-for="md in MODES" :key="md.id" type="button"
          class="min-h-24 p-3 rounded-lg border-2 bg-card text-left flex flex-col gap-1"
          :style="{ borderColor: mode === md.id ? 'var(--accent)' : 'var(--line)' }"
          :aria-pressed="mode === md.id"
          @click="mode = md.id"
        >
          <span class="text-[17px] font-bold"><span :class="{ 'hl-mark': mode === md.id }">{{ md.name }}</span></span>
          <span class="text-sm muted leading-snug">{{ md.desc }}</span>
        </button>
      </div>
    </section>

    <!-- Sources -->
    <section class="card px-4 pb-3 flex flex-col">
      <div class="card-head">
        <h2 class="m-0 text-lg font-extrabold">Sources</h2>
        <button v-if="sources.length" type="button" class="btn-text -mr-2" @click="toggleAllSources">
          {{ off.size ? 'Select all' : 'Clear all' }}
        </button>
      </div>
      <span class="pt-2.5 pb-1 text-sm muted">
        <template v-if="sources.length">{{ sourceCount }} of {{ sources.length }} selected</template>
        <template v-else>No sources yet. <RouterLink :to="`/folders/${fid}/datasources?import=1`">Import one</RouterLink>.</template>
      </span>
      <div class="max-h-[380px] overflow-y-auto -mx-4 px-4">
        <div
          v-for="r in rows" :key="r.kind === 'group' ? `g${r.g.folder.id}` : `l${r.id}`"
          class="flex items-center gap-1 border-b border-hair last:border-b-0"
          :style="{ paddingLeft: r.depth * 30 + 'px' }"
        >
          <template v-if="r.kind === 'group'">
            <button type="button" class="src-row" :aria-pressed="groupState(r.g) === 'on'" @click="toggleGroup(r.g)">
              <CheckMark :state="groupState(r.g)" />
              <FolderIcon :size="20" fill="#FFE75A" stroke="#1F2328" :stroke-width="1.6" class="shrink-0" />
              <span class="flex-1 min-w-0 flex flex-col gap-px">
                <span class="text-[15px] font-bold leading-snug">{{ r.g.folder.name }}</span>
                <span class="text-[13px] muted">{{ groupMeta(r.g) }}</span>
              </span>
            </button>
            <button
              type="button" class="icon-btn-bare"
              :aria-label="(collapsed.has(r.g.folder.id) ? 'Expand ' : 'Collapse ') + r.g.folder.name"
              :aria-expanded="!collapsed.has(r.g.folder.id)"
              @click="toggleCollapsed(r.g.folder.id)"
            >
              <ChevronRight :size="18" :stroke-width="2.2" class="transition-transform" :class="{ 'rotate-90': !collapsed.has(r.g.folder.id) }" />
            </button>
          </template>
          <button v-else type="button" class="src-row" :aria-pressed="!off.has(r.id)" @click="toggleLeaf(r.id)">
            <CheckMark :state="off.has(r.id) ? 'off' : 'on'" />
            <span class="flex-1 min-w-0 flex flex-col gap-px">
              <span class="text-[15px] font-semibold leading-snug">{{ r.name }}</span>
              <span class="text-[13px] muted">{{ plural(r.count, 'question') }}</span>
            </span>
          </button>
        </div>
      </div>
    </section>

    <!-- Topics -->
    <section class="card px-4 pb-3 flex flex-col gap-3">
      <div class="card-head">
        <h2 class="m-0 text-lg font-extrabold">Topics</h2>
        <button v-if="pickedValid.length" type="button" class="btn-text -mr-2" @click="picked = new Set()">Use all topics</button>
      </div>
      <p v-if="!pickedValid.length" class="m-0 text-[15px] muted leading-snug">
        {{ topicList?.length ? 'Every topic is in. Pick some below to narrow it down.' : 'These sources have no topics.' }}
      </p>
      <div v-else class="flex flex-wrap gap-1.5">
        <button
          v-for="c in chips" :key="c.ids.join()" type="button"
          class="h-9 pl-3 pr-2 rounded-full border-0 bg-accent text-on-accent text-sm font-semibold inline-flex items-center gap-1.5"
          :aria-label="`Remove ${c.label}`" @click="unpick(c.ids)"
        >
          {{ c.label }} <X :size="14" :stroke-width="2.6" />
        </button>
      </div>
      <template v-if="topicList?.length">
        <label class="h-[46px] flex items-center gap-2.5 px-3 rounded-lg border-[1.5px] border-line bg-card-sunk focus-within:border-accent">
          <Search :size="18" class="muted shrink-0" />
          <span class="sr-only">Search topics</span>
          <input
            v-model="topicQuery" type="search" :placeholder="`Search ${topicIds.length} topics`"
            class="flex-1 min-w-0 border-0 bg-transparent text-base text-ink outline-none"
          />
        </label>
        <div v-if="weakIds.length" class="flex justify-between items-center gap-3">
          <span class="text-sm muted">Weakest first</span>
          <button
            type="button"
            class="h-10 px-3 rounded-lg border-[1.5px] border-hl-edge bg-hl-soft text-ink text-sm font-bold"
            @click="picked = new Set(weakIds)"
          >Pick all under {{ WEAK }}%</button>
        </div>
        <div class="max-h-[300px] overflow-y-auto -mx-4 px-4 border-t border-hair">
          <div
            v-for="n in topicRows" :key="n.id"
            class="flex items-center gap-1 border-b border-hair"
            :style="{ paddingLeft: n.depth * 30 + 'px' }"
          >
            <button type="button" class="src-row" :aria-pressed="topicState(n) === 'on'" @click="toggleTopic(n)">
              <CheckMark :state="topicState(n)" />
              <FolderIcon v-if="n.children.length" :size="20" fill="#FFE75A" stroke="#1F2328" :stroke-width="1.6" class="shrink-0" />
              <span class="flex-1 min-w-0 flex flex-col gap-px">
                <span class="text-[15px] leading-snug" :class="n.children.length ? 'font-bold' : 'font-semibold'">
                  <span :class="{ 'hl-mark !bg-hl-soft': !n.children.length && n.stat && isWeak(n.stat, WEAK) }">{{ n.name }}</span>
                </span>
                <span class="text-[13px] muted">{{ topicMeta(n) }}</span>
              </span>
              <span class="text-sm muted tabular-nums">{{ n.stat ? `${n.stat.accuracy}% of ${n.stat.answered}` : 'new' }}</span>
            </button>
            <button
              v-if="n.children.length && !topicQuery.trim()" type="button" class="icon-btn-bare"
              :aria-label="(expanded.has(n.id) ? 'Collapse ' : 'Expand ') + n.name"
              :aria-expanded="expanded.has(n.id)"
              @click="toggleExpanded(n.id)"
            >
              <ChevronRight :size="18" :stroke-width="2.2" class="transition-transform" :class="{ 'rotate-90': expanded.has(n.id) }" />
            </button>
          </div>
          <p v-if="!topicRows.length" class="m-0 py-4 text-[15px] muted">No topics match that search.</p>
        </div>
      </template>
    </section>

    <!-- Questions -->
    <section class="card px-4 pb-1.5 flex flex-col">
      <h2 class="card-head">Questions</h2>
      <div class="h-[72px] flex items-center justify-between" role="group" aria-label="Number of questions">
        <button
          v-for="c in COUNTS" :key="c.value" type="button"
          class="relative w-[50px] h-12 border-0 bg-transparent text-[19px]"
          :style="{ fontWeight: count === c.value ? 800 : 600, color: count === c.value ? 'var(--ink)' : 'var(--muted)' }"
          :aria-pressed="count === c.value" @click="count = c.value"
        >
          <HandCircle v-if="count === c.value" class="absolute -left-0.5 top-0.5" />
          <span class="relative">{{ c.label }}</span>
        </button>
      </div>
      <ToggleRow v-model="wrongOnly" label="Only questions I got wrong" hint="Skips anything you have answered right" />
      <ToggleRow v-model="flaggedOnly" label="Only flagged questions" hint="Questions you marked during a quiz" />
      <div v-if="wrongOnly && flaggedOnly" class="flex items-center justify-between gap-3 min-h-14 border-t border-hair">
        <span class="text-[15px]">Match</span>
        <div class="inline-flex rounded-lg border border-line overflow-hidden" role="group" aria-label="How to combine the two filters">
          <button
            v-for="v in (['and', 'or'] as const)" :key="v" type="button"
            class="min-h-10 px-3 border-0 text-sm font-bold"
            :class="combinator === v ? 'bg-accent text-on-accent' : 'bg-card text-muted'"
            :aria-pressed="combinator === v" @click="combinator = v"
          >{{ v === 'and' ? 'Both' : 'Either' }}</button>
        </div>
      </div>
    </section>

    <!-- Summary + start -->
    <section class="card p-4 flex flex-col gap-3 sticky bottom-3 shadow-[0_1px_0_var(--line),0_-8px_24px_var(--shadow)]">
      <p class="m-0 hand text-[19px] leading-snug">{{ summary }}</p>
      <p v-if="blocker" class="m-0 text-[15px] font-semibold text-pen-red">{{ blocker }}</p>
      <p v-if="submitError" class="m-0 text-[15px] font-semibold text-pen-red" role="alert">{{ submitError }}</p>
      <button type="button" class="btn btn-primary text-[17px]" :disabled="!!blocker || pending" @click="submit">
        {{ pending ? 'Starting…' : 'Start quiz' }}
      </button>
    </section>
  </main>
</template>

<style scoped>
.src-row {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 12px;
  min-height: 52px;
  padding: 4px 0;
  border: none;
  background: transparent;
  text-align: left;
  color: var(--ink);
}
</style>
