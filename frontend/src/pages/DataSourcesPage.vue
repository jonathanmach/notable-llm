<script setup lang="ts">
import { computed, ref, nextTick, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useQuery, useMutation, useQueryClient } from '@tanstack/vue-query'
import { Plus, FolderPlus, ChevronRight, Folder as FolderIcon, Pencil, FolderInput, Trash2 } from 'lucide-vue-next'
import { api, type DataSource, type DataSourceFolder } from '../api/client'
import BackButton from '../components/BackButton.vue'
import ActionMenu, { type MenuItem } from '../components/ActionMenu.vue'
import ToggleRow from '../components/ToggleRow.vue'
import { buildSourceTree, descendantIds, groupQuestionCount, type SourceGroup } from '../lib/tree'
import { plural } from '../lib/format'

const route = useRoute()
const qc = useQueryClient()
const fid = computed(() => Number(route.params.id))

const { data: folders } = useQuery({ queryKey: ['folders'], queryFn: api.getFolders })
const notebook = computed(() => folders.value?.find(f => f.id === fid.value))
const { data: sourcesData, isLoading } = useQuery({ queryKey: ['datasources', fid], queryFn: () => api.getDataSources(fid.value) })
const { data: groupsData } = useQuery({ queryKey: ['datasource-folders', fid], queryFn: () => api.getDataSourceFolders(fid.value) })
const sources = computed(() => sourcesData.value ?? [])
const groups = computed(() => groupsData.value ?? [])
const tree = computed(() => buildSourceTree(groups.value, sources.value))

// Expanded groups persist per notebook.
const storeKey = computed(() => `datasource_expanded_${fid.value}`)
function loadExpanded(): Set<number> {
  try { return new Set(JSON.parse(localStorage.getItem(storeKey.value) ?? '[]') as number[]) } catch { return new Set() }
}
const expanded = ref(loadExpanded())
function setExpanded(next: Set<number>) {
  expanded.value = next
  try { localStorage.setItem(storeKey.value, JSON.stringify([...next])) } catch { /* storage unavailable */ }
}
function toggleExpanded(id: number) {
  const next = new Set(expanded.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  setExpanded(next)
}

type Row = { kind: 'group'; g: SourceGroup; depth: number } | { kind: 'leaf'; s: DataSource; depth: number }
const rows = computed<Row[]>(() => {
  const out: Row[] = []
  const walk = (g: SourceGroup) => {
    out.push({ kind: 'group', g, depth: g.depth })
    if (!expanded.value.has(g.folder.id)) return
    g.children.forEach(walk)
    g.leaves.forEach(s => out.push({ kind: 'leaf', s, depth: g.depth + 1 }))
  }
  tree.value.groups.forEach(walk)
  tree.value.leaves.forEach(s => out.push({ kind: 'leaf', s, depth: 0 }))
  return out
})

const invalidate = () => {
  qc.invalidateQueries({ queryKey: ['datasources', fid] })
  qc.invalidateQueries({ queryKey: ['datasource-folders', fid] })
}

// ── Panels ─────────────────────────────────────
type Panel =
  | { kind: 'import' }
  | { kind: 'new-group' }
  | { kind: 'rename-group'; group: DataSourceFolder }
  | { kind: 'move-group'; group: DataSourceFolder }
  | { kind: 'delete-group'; group: DataSourceFolder }
  | { kind: 'rename-source'; source: DataSource }
  | { kind: 'move-source'; source: DataSource }
  | { kind: 'delete-source'; source: DataSource }
const panel = ref<Panel | null>(null)
const error = ref('')
const firstInput = ref<HTMLInputElement | null>(null)

const importForm = ref({ name: '', description: '', file_path: '', parent_id: null as number | null })
const groupForm = ref({ name: '', description: '', parent_id: null as number | null })
const renameValue = ref('')
const moveTarget = ref<number | null>(null)
const cascade = ref(false)

async function open(p: Panel) {
  error.value = ''
  panel.value = p
  if (p.kind === 'import') importForm.value = { name: '', description: '', file_path: '', parent_id: null }
  if (p.kind === 'rename-group') renameValue.value = p.group.name
  if (p.kind === 'rename-source') renameValue.value = p.source.name
  if (p.kind === 'move-group') moveTarget.value = p.group.parent_id ?? null
  if (p.kind === 'move-source') moveTarget.value = p.source.data_source_folder_id ?? null
  if (p.kind === 'delete-group') cascade.value = false
  await nextTick()
  firstInput.value?.focus()
  window.scrollTo({ top: 0, behavior: 'smooth' })
}
function close() {
  panel.value = null
  error.value = ''
}
function newGroup(parent: number | null) {
  groupForm.value = { name: '', description: '', parent_id: parent }
  open({ kind: 'new-group' })
}

onMounted(() => { if (route.query.import) open({ kind: 'import' }) })

const onErr = (e: Error) => { error.value = e.message }
const importMut = useMutation({
  mutationFn: () => api.importDataSource(fid.value, { ...importForm.value, name: importForm.value.name.trim(), file_path: importForm.value.file_path.trim() }),
  onSuccess: () => { invalidate(); close() },
  onError: onErr,
})
const groupMut = useMutation({
  mutationFn: () => api.createDataSourceFolder(fid.value, {
    name: groupForm.value.name.trim(),
    description: groupForm.value.description,
    parent_id: groupForm.value.parent_id ?? undefined,
  }),
  onSuccess: created => {
    invalidate()
    if (created?.parent_id != null) setExpanded(new Set(expanded.value).add(created.parent_id))
    close()
  },
  onError: onErr,
})
const renameMut = useMutation({
  mutationFn: (): Promise<unknown> => {
    const p = panel.value
    const name = renameValue.value.trim()
    if (p?.kind === 'rename-group') return api.updateDataSourceFolder(p.group.id, { name })
    if (p?.kind === 'rename-source') return api.updateDataSource(p.source.id, { name })
    return Promise.reject(new Error('Nothing to rename'))
  },
  onSuccess: () => { invalidate(); close() },
  onError: onErr,
})
const moveMut = useMutation({
  mutationFn: (): Promise<unknown> => {
    const p = panel.value
    const t = moveTarget.value
    if (p?.kind === 'move-group') return api.updateDataSourceFolder(p.group.id, t == null ? { clear_parent: true } : { parent_id: t })
    if (p?.kind === 'move-source') return api.updateDataSource(p.source.id, t == null ? { clear_folder: true } : { data_source_folder_id: t })
    return Promise.reject(new Error('Nothing to move'))
  },
  onSuccess: () => { invalidate(); close() },
  onError: onErr,
})
const deleteMut = useMutation({
  mutationFn: () => {
    const p = panel.value
    if (p?.kind === 'delete-group') return api.deleteDataSourceFolder(p.group.id, cascade.value)
    if (p?.kind === 'delete-source') return api.deleteDataSource(p.source.id)
    return Promise.reject(new Error('Nothing to delete'))
  },
  onSuccess: () => {
    invalidate()
    qc.invalidateQueries({ queryKey: ['analytics', fid] })
    close()
  },
  onError: onErr,
})

const moveTargets = computed(() => {
  const p = panel.value
  if (p?.kind === 'move-group') {
    const invalid = descendantIds(groups.value, p.group.id)
    return groups.value.filter(g => !invalid.has(g.id))
  }
  return groups.value
})

const groupMenu = (g: DataSourceFolder): MenuItem[] => [
  { label: 'New group inside', icon: FolderPlus, onSelect: () => newGroup(g.id) },
  { label: 'Rename', icon: Pencil, onSelect: () => open({ kind: 'rename-group', group: g }) },
  { label: 'Move', icon: FolderInput, onSelect: () => open({ kind: 'move-group', group: g }) },
  { label: 'Delete', icon: Trash2, danger: true, onSelect: () => open({ kind: 'delete-group', group: g }) },
]
const sourceMenu = (s: DataSource): MenuItem[] => [
  { label: 'Rename', icon: Pencil, onSelect: () => open({ kind: 'rename-source', source: s }) },
  { label: 'Move', icon: FolderInput, onSelect: () => open({ kind: 'move-source', source: s }) },
  { label: 'Delete', icon: Trash2, danger: true, onSelect: () => open({ kind: 'delete-source', source: s }) },
]
const panelName = computed(() => {
  const p = panel.value
  if (!p) return ''
  if ('group' in p) return p.group.name
  if ('source' in p) return p.source.name
  return ''
})
</script>

<template>
  <main class="page">
    <div class="flex items-center gap-3">
      <BackButton :to="`/folders/${fid}`" label="Back to notebook" />
      <div class="flex flex-col min-w-0">
        <h1 class="m-0 text-[26px] font-extrabold tracking-tight leading-tight">Dividers</h1>
        <span class="text-sm muted truncate">{{ notebook?.name }}</span>
      </div>
    </div>

    <div class="grid grid-cols-2 gap-2">
      <button type="button" class="btn btn-outline min-h-12!" @click="newGroup(null)"><FolderPlus :size="18" /> New group</button>
      <button type="button" class="btn btn-primary min-h-12!" @click="open({ kind: 'import' })"><Plus :size="18" :stroke-width="2.4" /> Import</button>
    </div>

    <!-- Import -->
    <form v-if="panel?.kind === 'import'" class="card px-4 pb-4 flex flex-col gap-3" @submit.prevent="importMut.mutate()">
      <h2 class="card-head">Import a JSON question bank</h2>
      <div>
        <label class="field-label" for="imp-name">Name</label>
        <input id="imp-name" ref="firstInput" v-model="importForm.name" class="input" placeholder="e.g. ACE Study Guide, chapter 4" />
      </div>
      <div>
        <label class="field-label" for="imp-desc">Description (optional)</label>
        <input id="imp-desc" v-model="importForm.description" class="input" />
      </div>
      <div>
        <label class="field-label" for="imp-path">File path on the server</label>
        <input id="imp-path" v-model="importForm.file_path" class="input font-mono text-sm!" placeholder="/data/ace-chapter-4.json" />
      </div>
      <div>
        <label class="field-label" for="imp-loc">Put it in</label>
        <select id="imp-loc" v-model="importForm.parent_id" class="input">
          <option :value="null">No group</option>
          <option v-for="g in groups" :key="g.id" :value="g.id">{{ g.name }}</option>
        </select>
      </div>
      <p v-if="error" class="m-0 text-sm font-semibold text-pen-red" role="alert">{{ error }}</p>
      <div class="grid grid-cols-2 gap-2">
        <button type="button" class="btn btn-outline" @click="close">Cancel</button>
        <button type="submit" class="btn btn-primary" :disabled="!importForm.name.trim() || !importForm.file_path.trim() || importMut.isPending.value">
          {{ importMut.isPending.value ? 'Importing…' : 'Import' }}
        </button>
      </div>
    </form>

    <!-- New group -->
    <form v-if="panel?.kind === 'new-group'" class="card px-4 pb-4 flex flex-col gap-3" @submit.prevent="groupForm.name.trim() && groupMut.mutate()">
      <h2 class="card-head">New group</h2>
      <div>
        <label class="field-label" for="grp-name">Name</label>
        <input id="grp-name" ref="firstInput" v-model="groupForm.name" class="input" placeholder="e.g. Udemy practice tests" />
      </div>
      <div>
        <label class="field-label" for="grp-desc">Description (optional)</label>
        <input id="grp-desc" v-model="groupForm.description" class="input" />
      </div>
      <div>
        <label class="field-label" for="grp-parent">Inside</label>
        <select id="grp-parent" v-model="groupForm.parent_id" class="input">
          <option :value="null">Nothing, top level</option>
          <option v-for="g in groups" :key="g.id" :value="g.id">{{ g.name }}</option>
        </select>
      </div>
      <p v-if="error" class="m-0 text-sm font-semibold text-pen-red" role="alert">{{ error }}</p>
      <div class="grid grid-cols-2 gap-2">
        <button type="button" class="btn btn-outline" @click="close">Cancel</button>
        <button type="submit" class="btn btn-primary" :disabled="!groupForm.name.trim() || groupMut.isPending.value">Create</button>
      </div>
    </form>

    <!-- Rename -->
    <form
      v-if="panel?.kind === 'rename-group' || panel?.kind === 'rename-source'"
      class="card px-4 pb-4 flex flex-col gap-3" @submit.prevent="renameValue.trim() && renameMut.mutate()"
    >
      <h2 class="card-head"><label for="rename">Rename</label></h2>
      <input id="rename" ref="firstInput" v-model="renameValue" class="input" @keydown.esc="close" />
      <p v-if="error" class="m-0 text-sm font-semibold text-pen-red" role="alert">{{ error }}</p>
      <div class="grid grid-cols-2 gap-2">
        <button type="button" class="btn btn-outline" @click="close">Cancel</button>
        <button type="submit" class="btn btn-primary" :disabled="!renameValue.trim() || renameMut.isPending.value">Save</button>
      </div>
    </form>

    <!-- Move -->
    <form
      v-if="panel?.kind === 'move-group' || panel?.kind === 'move-source'"
      class="card px-4 pb-4 flex flex-col gap-3" @submit.prevent="moveMut.mutate()"
    >
      <h2 class="card-head"><label for="move">Move “{{ panelName }}” into</label></h2>
      <select id="move" v-model="moveTarget" class="input">
        <option :value="null">No group, top level</option>
        <option v-for="g in moveTargets" :key="g.id" :value="g.id">{{ g.name }}</option>
      </select>
      <p v-if="error" class="m-0 text-sm font-semibold text-pen-red" role="alert">{{ error }}</p>
      <div class="grid grid-cols-2 gap-2">
        <button type="button" class="btn btn-outline" @click="close">Cancel</button>
        <button type="submit" class="btn btn-primary" :disabled="moveMut.isPending.value">Move</button>
      </div>
    </form>

    <!-- Delete -->
    <div
      v-if="panel?.kind === 'delete-group' || panel?.kind === 'delete-source'"
      class="card px-4 pb-4 flex flex-col gap-3" role="alertdialog" aria-labelledby="del-title"
    >
      <h2 id="del-title" class="card-head">Delete “{{ panelName }}”?</h2>
      <p class="m-0 text-[15px] muted">
        <template v-if="panel.kind === 'delete-source'">This removes the source and all of its questions and answers.</template>
        <template v-else-if="cascade">This also deletes every group and source inside it, with their questions.</template>
        <template v-else>Only the empty group is removed. A group with anything inside needs the switch below.</template>
      </p>
      <ToggleRow v-if="panel.kind === 'delete-group'" v-model="cascade" label="Delete everything inside too" />
      <p v-if="error" class="m-0 text-sm font-semibold text-pen-red" role="alert">{{ error }}</p>
      <div class="grid grid-cols-2 gap-2">
        <button type="button" class="btn btn-outline" @click="close">Cancel</button>
        <button type="button" class="btn btn-danger" :disabled="deleteMut.isPending.value" @click="deleteMut.mutate()">
          {{ deleteMut.isPending.value ? 'Deleting…' : 'Delete' }}
        </button>
      </div>
    </div>

    <!-- Tree -->
    <div v-if="rows.length" class="flex flex-col gap-1.5">
      <div v-for="r in rows" :key="r.kind === 'group' ? `g${r.g.folder.id}` : `s${r.s.id}`" :style="{ marginLeft: r.depth * 20 + 'px' }">
        <div v-if="r.kind === 'group'" class="card flex items-center gap-1 pl-1 pr-1">
          <button
            type="button" class="flex-1 min-w-0 flex items-center gap-2 min-h-[60px] border-0 bg-transparent text-left px-2"
            :aria-expanded="expanded.has(r.g.folder.id)" @click="toggleExpanded(r.g.folder.id)"
          >
            <ChevronRight :size="18" class="muted shrink-0 transition-transform" :class="{ 'rotate-90': expanded.has(r.g.folder.id) }" />
            <FolderIcon :size="20" fill="#FFE75A" stroke="#1F2328" :stroke-width="1.6" class="shrink-0" />
            <span class="flex-1 min-w-0 flex flex-col gap-px">
              <span class="text-[15px] font-bold truncate">{{ r.g.folder.name }}</span>
              <span class="text-[13px] muted">
                {{ plural(r.g.children.length + r.g.leaves.length, 'item') }} · {{ plural(groupQuestionCount(r.g), 'question') }}
              </span>
            </span>
          </button>
          <ActionMenu :items="groupMenu(r.g.folder)" :label="`Options for ${r.g.folder.name}`" bare />
        </div>
        <div v-else class="card flex items-center gap-3 pl-3.5 pr-1 min-h-[60px]">
          <span class="w-1.5 h-7 rounded-[3px] shrink-0" :style="{ background: r.s.data_source_folder_id == null ? 'var(--rule)' : 'var(--accent)' }" />
          <span class="flex-1 min-w-0 flex flex-col gap-px">
            <span class="text-[15px] font-semibold truncate">{{ r.s.name }}</span>
            <span class="text-[13px] muted tabular-nums">{{ r.s.question_count }} cards</span>
          </span>
          <ActionMenu :items="sourceMenu(r.s)" :label="`Options for ${r.s.name}`" bare />
        </div>
      </div>
    </div>

    <div v-else-if="!isLoading && !panel" class="text-center py-10 flex flex-col items-center gap-2">
      <p class="hand text-2xl m-0">No dividers yet.</p>
      <p class="m-0 muted">Import a JSON question bank to fill this notebook.</p>
    </div>
  </main>
</template>
