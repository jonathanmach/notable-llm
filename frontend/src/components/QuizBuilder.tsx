import { useState, useEffect, useMemo, type ReactElement } from 'react'
import { useNavigate } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { api } from '../api/client'
import type { Question, DataSource, DataSourceFolder } from '../api/client'
import { ArrowLeft, Search, Shuffle, ChevronDown, ChevronRight, Folder as FolderIcon, FolderOpen, FileJson } from 'lucide-react'

const MODES = [
  { value: 'practice', label: 'Practice', desc: 'Instant feedback after each answer' },
  { value: 'exam', label: 'Exam', desc: 'No feedback until the end' },
  { value: 'review', label: 'Review', desc: 'Like practice, great for mistakes' },
]

const PRESETS = [10, 20, 30, 40, 50]

const inputCls = 'w-full border border-gray-200 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 placeholder-gray-400 dark:placeholder-gray-500 rounded-lg px-3 py-2 text-sm focus:outline-none focus:border-blue-400'
const selectCls = 'w-full border border-gray-200 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 rounded-lg px-3 py-2 text-sm focus:outline-none focus:border-blue-400'

export interface QuizConfig {
  name?: string
  mode: string
  question_ids: number[]
  count?: number
  datasources?: number[]
  datasource_folders?: number[]
  topic?: string
  wrong_only?: boolean
  flagged_only?: boolean
  filter_combinator?: 'and' | 'or'
}

interface Props {
  folderId: number
  title: string
  submitLabel: string
  pendingLabel: string
  showName?: boolean
  initialWrongOnly?: boolean
  onSubmit: (cfg: QuizConfig) => void
  isPending: boolean
  randomize?: boolean
}

interface TreeGroup {
  folder: DataSourceFolder
  children: TreeGroup[]
  leaves: DataSource[]
  depth: number
}

function buildTree(folders: DataSourceFolder[], sources: DataSource[]) {
  const foldersByParent = new Map<number | null, DataSourceFolder[]>()
  for (const f of folders) {
    const key = f.parent_id ?? null
    const arr = foldersByParent.get(key) ?? []
    arr.push(f)
    foldersByParent.set(key, arr)
  }
  const sourcesByFolder = new Map<number | null, DataSource[]>()
  for (const s of sources) {
    const key = s.data_source_folder_id ?? null
    const arr = sourcesByFolder.get(key) ?? []
    arr.push(s)
    sourcesByFolder.set(key, arr)
  }
  const build = (parentId: number | null, depth: number): TreeGroup[] => {
    const kids = foldersByParent.get(parentId) ?? []
    return kids.map(folder => ({
      folder,
      depth,
      leaves: sourcesByFolder.get(folder.id) ?? [],
      children: build(folder.id, depth + 1),
    }))
  }
  return { groups: build(null, 0), leaves: sourcesByFolder.get(null) ?? [] }
}

function collectDescendantLeafIds(g: TreeGroup): number[] {
  const out: number[] = g.leaves.map(l => l.id)
  for (const c of g.children) out.push(...collectDescendantLeafIds(c))
  return out
}

function collectDescendantFolderIds(g: TreeGroup): number[] {
  const out: number[] = [g.folder.id]
  for (const c of g.children) out.push(...collectDescendantFolderIds(c))
  return out
}

export function QuizBuilder({
  folderId, title, submitLabel, pendingLabel, showName = false,
  initialWrongOnly = false, onSubmit, isPending, randomize = false,
}: Props) {
  const nav = useNavigate()

  const [name, setName] = useState('')
  const [mode, setMode] = useState('practice')
  const [selectedFolders, setSelectedFolders] = useState<Set<number>>(new Set())
  const [selectedLeaves, setSelectedLeaves] = useState<Set<number>>(new Set())
  const [expanded, setExpanded] = useState<Set<number>>(new Set())
  const [topic, setTopic] = useState('')
  const [wrongOnly, setWrongOnly] = useState(initialWrongOnly)
  const [flaggedOnly, setFlaggedOnly] = useState(false)
  const [filterCombinator, setFilterCombinator] = useState<'and' | 'or'>('and')
  const [randomCount, setRandomCount] = useState<number | ''>(randomize ? 10 : '')
  const [selected, setSelected] = useState<Set<number>>(new Set())
  const [search, setSearch] = useState('')

  const { data: sources = [] } = useQuery({ queryKey: ['datasources', folderId], queryFn: () => api.getDataSources(folderId) })
  const { data: folderRows = [] } = useQuery({ queryKey: ['datasource-folders', folderId], queryFn: () => api.getDataSourceFolders(folderId) })
  const tree = useMemo(() => buildTree(folderRows, sources), [folderRows, sources])

  // Compute effective leaf ids from selection state.
  const effectiveLeafIds = useMemo(() => {
    const set = new Set<number>(selectedLeaves)
    const walk = (g: TreeGroup) => {
      if (selectedFolders.has(g.folder.id)) {
        for (const id of collectDescendantLeafIds(g)) set.add(id)
      } else {
        for (const c of g.children) walk(c)
      }
    }
    for (const g of tree.groups) walk(g)
    return [...set]
  }, [selectedFolders, selectedLeaves, tree])

  const folderIdsForApi = useMemo(() => [...selectedFolders].sort((a, b) => a - b), [selectedFolders])
  const leafIdsOnlyForApi = useMemo(() => [...selectedLeaves].sort((a, b) => a - b), [selectedLeaves])
  const dsKey = leafIdsOnlyForApi.join(',') + '|' + folderIdsForApi.join(',')

  const anyFilter = folderIdsForApi.length + leafIdsOnlyForApi.length > 0
  const { data: topics = [] } = useQuery({
    queryKey: ['topics', dsKey],
    queryFn: () => api.getTopics(
      leafIdsOnlyForApi.length ? leafIdsOnlyForApi : undefined,
      folderIdsForApi.length ? folderIdsForApi : undefined,
    ),
  })
  const { data: questions = [], isFetching } = useQuery({
    queryKey: ['questions', folderId, dsKey, topic, wrongOnly, flaggedOnly, filterCombinator],
    queryFn: () => api.getQuestions({
      folder: anyFilter ? undefined : folderId,
      datasources: leafIdsOnlyForApi.length ? leafIdsOnlyForApi : undefined,
      datasourceFolders: folderIdsForApi.length ? folderIdsForApi : undefined,
      topic: topic || undefined,
      wrongOnly,
      flaggedOnly,
      filterCombinator: (wrongOnly && flaggedOnly) ? filterCombinator : undefined,
    }),
    enabled: !randomize,
  })

  useEffect(() => { setSelected(new Set()) }, [dsKey, topic, wrongOnly, flaggedOnly, filterCombinator])

  const filtered = randomize ? [] : questions.filter(q => !search || q.content.toLowerCase().includes(search.toLowerCase()))

  const shuffle = (count?: number) => {
    const n = count ?? Number(randomCount)
    const pool = filtered.length > 0 ? filtered : questions
    if (!n || n >= pool.length) { setSelected(new Set(pool.map(q => q.id))); return }
    setSelected(new Set([...pool].sort(() => Math.random() - 0.5).slice(0, n).map(q => q.id)))
  }

  const toggle = (q: Question) => {
    setSelected(s => { const next = new Set(s); next.has(q.id) ? next.delete(q.id) : next.add(q.id); return next })
  }

  // Tri-state helpers for the source tree.
  const folderState = (g: TreeGroup): 'checked' | 'unchecked' | 'indeterminate' => {
    if (selectedFolders.has(g.folder.id)) return 'checked'
    const leaves = collectDescendantLeafIds(g)
    if (leaves.length === 0 && g.children.length === 0) return 'unchecked'
    let any = false
    let all = true
    for (const id of leaves) {
      if (selectedLeaves.has(id)) any = true
      else all = false
    }
    // Check descendant folders selected
    for (const c of g.children) {
      const st = folderState(c)
      if (st !== 'unchecked') any = true
      if (st !== 'checked') all = false
    }
    if (!any) return 'unchecked'
    if (all && leaves.length > 0) return 'checked'
    return 'indeterminate'
  }

  const toggleFolder = (g: TreeGroup) => {
    const st = folderState(g)
    const nextFolders = new Set(selectedFolders)
    const nextLeaves = new Set(selectedLeaves)
    const descFolders = collectDescendantFolderIds(g)
    const descLeaves = collectDescendantLeafIds(g)
    if (st === 'checked') {
      for (const id of descFolders) nextFolders.delete(id)
      for (const id of descLeaves) nextLeaves.delete(id)
    } else {
      // clear granular descendants, use folder-level marker for compactness
      for (const id of descFolders) nextFolders.delete(id)
      nextFolders.add(g.folder.id)
      for (const id of descLeaves) nextLeaves.delete(id)
    }
    setSelectedFolders(nextFolders)
    setSelectedLeaves(nextLeaves)
  }

  const toggleLeaf = (leaf: DataSource) => {
    setSelectedLeaves(prev => {
      const next = new Set(prev)
      next.has(leaf.id) ? next.delete(leaf.id) : next.add(leaf.id)
      return next
    })
  }

  const toggleExpanded = (id: number) => {
    setExpanded(prev => {
      const next = new Set(prev)
      next.has(id) ? next.delete(id) : next.add(id)
      return next
    })
  }

  const renderGroup = (g: TreeGroup): ReactElement => {
    const isOpen = expanded.has(g.folder.id)
    const st = folderState(g)
    return (
      <div key={`f-${g.folder.id}`}>
        <div className="flex items-center gap-1.5 py-1" style={{ paddingLeft: g.depth * 14 }}>
          <button
            onClick={() => toggleExpanded(g.folder.id)}
            className="p-0.5 text-gray-400 dark:text-gray-500 hover:text-gray-700 dark:hover:text-gray-300"
          >
            {isOpen ? <ChevronDown size={14} /> : <ChevronRight size={14} />}
          </button>
          <input
            type="checkbox"
            checked={st === 'checked'}
            ref={el => { if (el) el.indeterminate = st === 'indeterminate' }}
            onChange={() => toggleFolder(g)}
            className="rounded"
          />
          {isOpen
            ? <FolderOpen size={15} className="text-amber-500" />
            : <FolderIcon size={15} className="text-amber-500" />}
          <span className="text-sm text-gray-700 dark:text-gray-300 truncate">{g.folder.name}</span>
        </div>
        {isOpen && (
          <div>
            {g.children.map(renderGroup)}
            {g.leaves.map(l => renderLeafRow(l, g.depth + 1))}
          </div>
        )}
      </div>
    )
  }

  const renderLeafRow = (l: DataSource, depth: number): ReactElement => (
    <div key={`l-${l.id}`} className="flex items-center gap-1.5 py-1" style={{ paddingLeft: depth * 14 + 20 }}>
      <input
        type="checkbox"
        checked={selectedLeaves.has(l.id) || isCoveredByFolder(l)}
        disabled={isCoveredByFolder(l)}
        onChange={() => toggleLeaf(l)}
        className="rounded"
      />
      <FileJson size={14} className="text-blue-500" />
      <span className="text-sm text-gray-700 dark:text-gray-300 truncate">{l.name}</span>
      <span className="ml-auto text-xs text-gray-400 dark:text-gray-500">{l.question_count}</span>
    </div>
  )

  const isCoveredByFolder = (l: DataSource): boolean => {
    if (l.data_source_folder_id == null) return false
    // Walk up ancestors — if any is in selectedFolders, this leaf is covered.
    let cur: number | null | undefined = l.data_source_folder_id
    const byId = new Map(folderRows.map(f => [f.id, f]))
    while (cur != null) {
      if (selectedFolders.has(cur)) return true
      const f = byId.get(cur)
      cur = f?.parent_id ?? null
    }
    return false
  }

  const count = Number(randomCount) || 10
  const canSubmit = (randomize || selected.size > 0) && (!showName || !!name.trim())
  const selectedIds = questions.filter(q => selected.has(q.id)).map(q => q.id)

  const submit = () => onSubmit({
    name: name.trim() || undefined,
    mode,
    question_ids: selectedIds,
    count: randomize ? count : undefined,
    datasources: leafIdsOnlyForApi.length ? leafIdsOnlyForApi : undefined,
    datasource_folders: folderIdsForApi.length ? folderIdsForApi : undefined,
    topic: topic || undefined,
    wrong_only: wrongOnly,
    flagged_only: flaggedOnly,
    filter_combinator: (wrongOnly && flaggedOnly) ? filterCombinator : undefined,
  })

  const hasSources = sources.length > 0 || folderRows.length > 0
  const totalSelected = effectiveLeafIds.length

  return (
    <div className="max-w-2xl mx-auto p-4">
      <div className="flex items-center gap-3 mb-5">
        <button onClick={() => nav(`/folders/${folderId}`)} className="p-2 text-gray-500 dark:text-gray-400 hover:text-gray-800 dark:hover:text-gray-200">
          <ArrowLeft size={18} />
        </button>
        <h1 className="text-xl font-bold text-gray-900 dark:text-gray-50">{title}</h1>
      </div>

      {showName && (
        <div className="mb-4">
          <label className="block text-xs font-semibold text-gray-400 dark:text-gray-500 uppercase tracking-wider mb-1">Quiz name</label>
          <input value={name} onChange={e => setName(e.target.value)} placeholder="e.g. GCP ACE — Week 1" className={inputCls} />
        </div>
      )}

      <div className="mb-4">
        <label className="block text-xs font-semibold text-gray-400 dark:text-gray-500 uppercase tracking-wider mb-2">Mode</label>
        <div className="grid grid-cols-3 gap-2">
          {MODES.map(m => (
            <button key={m.value} onClick={() => setMode(m.value)}
              className={`p-3 rounded-xl border-2 text-left transition-all ${mode === m.value ? 'border-blue-500 bg-blue-50 dark:bg-blue-900/20' : 'border-gray-200 dark:border-gray-700 hover:border-gray-300 dark:hover:border-gray-600'}`}>
              <p className={`text-sm font-semibold ${mode === m.value ? 'text-blue-700 dark:text-blue-400' : 'text-gray-800 dark:text-gray-200'}`}>{m.label}</p>
              <p className="text-xs text-gray-500 dark:text-gray-400 mt-0.5">{m.desc}</p>
            </button>
          ))}
        </div>
      </div>

      <div className="mb-3">
        <div className="flex items-center justify-between mb-1">
          <label className="text-xs font-semibold text-gray-400 dark:text-gray-500 uppercase tracking-wider">Sources</label>
          {(selectedFolders.size > 0 || selectedLeaves.size > 0) && (
            <button
              onClick={() => { setSelectedFolders(new Set()); setSelectedLeaves(new Set()) }}
              className="text-xs text-gray-500 dark:text-gray-400 hover:underline"
            >Clear</button>
          )}
        </div>
        {hasSources ? (
          <div className="border border-gray-200 dark:border-gray-700 rounded-xl p-2 bg-gray-50 dark:bg-gray-800/50 max-h-56 overflow-y-auto">
            {tree.groups.map(renderGroup)}
            {tree.leaves.map(l => renderLeafRow(l, 0))}
          </div>
        ) : (
          <p className="text-sm text-gray-400 dark:text-gray-500">No data sources.</p>
        )}
        <p className="text-xs text-gray-400 dark:text-gray-500 mt-1">
          {folderIdsForApi.length + leafIdsOnlyForApi.length === 0
            ? 'All sources'
            : `${totalSelected} source${totalSelected === 1 ? '' : 's'} selected`}
        </p>
      </div>

      <div className="mb-3">
        <label className="block text-xs font-semibold text-gray-400 dark:text-gray-500 uppercase tracking-wider mb-1">Topic</label>
        <select value={topic} onChange={e => setTopic(e.target.value)} className={selectCls}>
          <option value="">All topics</option>
          {topics.map(t => <option key={t} value={t}>{t}</option>)}
        </select>
      </div>

      <label className="flex items-center gap-2 mb-2 cursor-pointer">
        <input type="checkbox" checked={wrongOnly} onChange={e => setWrongOnly(e.target.checked)} className="rounded" />
        <span className="text-sm text-gray-700 dark:text-gray-300">Only previously wrong questions</span>
      </label>

      <label className={`flex items-center gap-2 cursor-pointer ${wrongOnly && flaggedOnly ? 'mb-2' : 'mb-4'}`}>
        <input type="checkbox" checked={flaggedOnly} onChange={e => setFlaggedOnly(e.target.checked)} className="rounded" />
        <span className="text-sm text-gray-700 dark:text-gray-300">Only flagged questions</span>
      </label>

      {wrongOnly && flaggedOnly && (
        <div className="flex items-center gap-2 mb-4 ml-6">
          <span className="text-xs text-gray-500 dark:text-gray-400">Match:</span>
          <div className="inline-flex rounded-lg border border-gray-200 dark:border-gray-600 overflow-hidden">
            {(['and', 'or'] as const).map(v => (
              <button
                key={v}
                type="button"
                onClick={() => setFilterCombinator(v)}
                className={`px-3 py-1 text-xs font-medium transition-colors ${
                  filterCombinator === v
                    ? 'bg-blue-600 text-white'
                    : 'bg-white dark:bg-gray-700 text-gray-600 dark:text-gray-300 hover:bg-gray-50 dark:hover:bg-gray-600'
                }`}
              >
                {v.toUpperCase()}
              </button>
            ))}
          </div>
        </div>
      )}

      {randomize ? (
        <div className="mb-5">
          <label className="block text-xs font-semibold text-gray-400 dark:text-gray-500 uppercase tracking-wider mb-2">Question count</label>
          <div className="flex items-center gap-1.5">
            <Shuffle size={13} className="text-gray-400 dark:text-gray-500 flex-shrink-0" />
            {PRESETS.map(n => (
              <button
                key={n}
                onClick={() => setRandomCount(n)}
                className={`px-3 py-1.5 rounded-lg text-sm font-medium border transition-all ${
                  randomCount === n
                    ? 'bg-blue-600 text-white border-blue-600'
                    : 'border-gray-200 dark:border-gray-600 text-gray-600 dark:text-gray-300 hover:border-blue-300 dark:hover:border-blue-600 hover:text-blue-600 dark:hover:text-blue-400'
                }`}
              >
                {n}
              </button>
            ))}
            <button
              onClick={() => setRandomCount(-1)}
              className={`px-3 py-1.5 rounded-lg text-sm font-medium border transition-all ${
                randomCount === -1
                  ? 'bg-blue-600 text-white border-blue-600'
                  : 'border-gray-200 dark:border-gray-600 text-gray-600 dark:text-gray-300 hover:border-blue-300 dark:hover:border-blue-600 hover:text-blue-600 dark:hover:text-blue-400'
              }`}
            >
              All
            </button>
          </div>
        </div>
      ) : (
        <>
          <div className="relative mb-2">
            <Search size={14} className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400" />
            <input value={search} onChange={e => setSearch(e.target.value)} placeholder="Search questions…"
              className={`${inputCls} pl-8`} />
          </div>

          <div className="flex items-center gap-1.5 mb-2">
            <Shuffle size={13} className="text-gray-400 dark:text-gray-500 flex-shrink-0" />
            {PRESETS.map(n => (
              <button
                key={n}
                onClick={() => { setRandomCount(n); shuffle(n) }}
                className={`px-2.5 py-1 rounded-lg text-xs font-medium border transition-all ${
                  randomCount === n
                    ? 'bg-blue-600 text-white border-blue-600'
                    : 'border-gray-200 dark:border-gray-600 text-gray-600 dark:text-gray-300 hover:border-blue-300 dark:hover:border-blue-600 hover:text-blue-600 dark:hover:text-blue-400'
                }`}
              >
                {n}
              </button>
            ))}
            <button
              onClick={() => { setRandomCount(''); shuffle() }}
              className="ml-auto text-xs text-gray-400 dark:text-gray-500 hover:text-gray-600 dark:hover:text-gray-300"
            >
              All random
            </button>
          </div>

          <div className="flex items-center justify-between mb-2">
            <p className="text-sm text-gray-500 dark:text-gray-400">{isFetching ? 'Loading…' : `${filtered.length} questions`}</p>
            <div className="flex gap-2">
              <button onClick={() => setSelected(new Set(filtered.map(q => q.id)))} className="text-xs text-blue-600 hover:underline">Select all</button>
              <button onClick={() => setSelected(new Set())} className="text-xs text-gray-500 dark:text-gray-400 hover:underline">Clear</button>
            </div>
          </div>

          <div className="max-h-80 overflow-y-auto space-y-1.5 mb-4 border border-gray-200 dark:border-gray-700 rounded-xl p-2 bg-gray-50 dark:bg-gray-800/50">
            {filtered.map(q => (
              <label key={q.id} className={`flex items-start gap-2.5 p-2.5 rounded-lg cursor-pointer transition-all ${selected.has(q.id) ? 'bg-blue-50 dark:bg-blue-900/20 border border-blue-200 dark:border-blue-800' : 'bg-white dark:bg-gray-800 border border-gray-100 dark:border-gray-700 hover:border-gray-200 dark:hover:border-gray-600'}`}>
                <input type="checkbox" checked={selected.has(q.id)} onChange={() => toggle(q)} className="mt-0.5 rounded flex-shrink-0" />
                <span className="text-sm text-gray-700 dark:text-gray-300 leading-snug">{q.content}</span>
                {q.topic && <span className="ml-auto text-xs bg-gray-100 dark:bg-gray-700 text-gray-500 dark:text-gray-400 px-1.5 py-0.5 rounded flex-shrink-0">{q.topic}</span>}
              </label>
            ))}
            {filtered.length === 0 && !isFetching && (
              <p className="text-center py-8 text-gray-400 dark:text-gray-600 text-sm">No questions match your filters.</p>
            )}
          </div>
        </>
      )}

      <div className="flex items-center justify-between">
        <p className="text-sm text-gray-500 dark:text-gray-400">
          {randomize
            ? randomCount === -1
              ? 'All questions'
              : `${count} questions`
            : `${selected.size} selected`}
        </p>
        <button
          onClick={submit}
          disabled={!canSubmit || isPending}
          className="px-5 py-2 bg-blue-600 text-white rounded-lg text-sm font-semibold hover:bg-blue-700 disabled:opacity-50"
        >
          {isPending ? pendingLabel : submitLabel}
        </button>
      </div>
    </div>
  )
}
