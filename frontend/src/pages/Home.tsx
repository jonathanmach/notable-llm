import { useMemo, useState, type ReactElement } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import { api } from '../api/client'
import type { Folder } from '../api/client'
import { Plus, ChevronRight, ChevronDown, BookOpen, Settings, FolderPlus } from 'lucide-react'

const COLORS = ['#3b82f6', '#10b981', '#f59e0b', '#ef4444', '#8b5cf6', '#06b6d4', '#f97316']
const EXPANDED_KEY = 'quiz_folders_expanded'

interface TreeNode {
  folder: Folder
  children: TreeNode[]
  depth: number
}

function buildTree(folders: Folder[]): TreeNode[] {
  const byParent = new Map<number | null, Folder[]>()
  for (const f of folders) {
    const key = f.parent_id ?? null
    const arr = byParent.get(key) ?? []
    arr.push(f)
    byParent.set(key, arr)
  }
  const build = (parentId: number | null, depth: number): TreeNode[] => {
    const kids = byParent.get(parentId) ?? []
    return kids.map(folder => ({ folder, depth, children: build(folder.id, depth + 1) }))
  }
  return build(null, 0)
}

function loadExpanded(): Set<number> {
  try {
    const raw = localStorage.getItem(EXPANDED_KEY)
    if (!raw) return new Set()
    return new Set(JSON.parse(raw) as number[])
  } catch {
    return new Set()
  }
}

export function Home() {
  const qc = useQueryClient()
  const nav = useNavigate()
  const [creating, setCreating] = useState(false)
  const [form, setForm] = useState<{ name: string; description: string; color: string; parent_id: number | null }>({
    name: '', description: '', color: COLORS[0], parent_id: null,
  })
  const [expanded, setExpanded] = useState<Set<number>>(loadExpanded)

  const { data: folders = [] } = useQuery({ queryKey: ['folders'], queryFn: api.getFolders })
  const tree = useMemo(() => buildTree(folders), [folders])

  const toggleExpanded = (id: number) => {
    setExpanded(prev => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      localStorage.setItem(EXPANDED_KEY, JSON.stringify([...next]))
      return next
    })
  }

  const createMut = useMutation({
    mutationFn: (f: Partial<Folder>) => api.createFolder(f),
    onSuccess: (created) => {
      qc.invalidateQueries({ queryKey: ['folders'] })
      setCreating(false)
      if (created?.parent_id != null) {
        setExpanded(prev => {
          const next = new Set(prev).add(created.parent_id as number)
          localStorage.setItem(EXPANDED_KEY, JSON.stringify([...next]))
          return next
        })
      }
      setForm({ name: '', description: '', color: COLORS[0], parent_id: null })
    },
  })

  const startCreate = (parentId: number | null) => {
    setForm({ name: '', description: '', color: COLORS[0], parent_id: parentId })
    setCreating(true)
  }

  const renderNode = (node: TreeNode): ReactElement => {
    const { folder: f, children, depth } = node
    const hasChildren = children.length > 0
    const isOpen = expanded.has(f.id)
    return (
      <div key={f.id}>
        <div
          className="flex items-center gap-2 p-3 bg-white dark:bg-gray-800 rounded-xl border border-gray-200 dark:border-gray-700 hover:border-blue-300 dark:hover:border-blue-600 hover:shadow-sm group transition-all"
          style={{ marginLeft: depth * 16 }}
        >
          <button
            onClick={() => hasChildren && toggleExpanded(f.id)}
            className={`p-0.5 text-gray-400 dark:text-gray-500 ${hasChildren ? 'hover:text-gray-700 dark:hover:text-gray-300' : 'invisible'}`}
            title={hasChildren ? (isOpen ? 'Collapse' : 'Expand') : ''}
          >
            {isOpen ? <ChevronDown size={16} /> : <ChevronRight size={16} />}
          </button>
          <div
            onClick={() => nav(`/folders/${f.id}`)}
            className="flex items-center gap-3 flex-1 min-w-0 cursor-pointer"
          >
            <div className="w-8 h-8 rounded-full flex items-center justify-center text-white text-sm font-bold flex-shrink-0"
              style={{ background: f.color || '#3b82f6' }}>
              {f.name[0]?.toUpperCase()}
            </div>
            <div className="flex-1 min-w-0">
              <p className="font-semibold text-gray-800 dark:text-gray-100 truncate">{f.name}</p>
              {f.description && <p className="text-xs text-gray-500 dark:text-gray-400 truncate">{f.description}</p>}
            </div>
          </div>
          <button
            onClick={(e) => { e.stopPropagation(); startCreate(f.id) }}
            className="p-1.5 text-gray-300 dark:text-gray-600 hover:text-blue-500 dark:hover:text-blue-400 transition-colors opacity-0 group-hover:opacity-100"
            title="New subfolder"
          >
            <FolderPlus size={15} />
          </button>
        </div>
        {hasChildren && isOpen && (
          <div className="mt-2 space-y-2">
            {children.map(renderNode)}
          </div>
        )}
      </div>
    )
  }

  return (
    <div className="max-w-2xl mx-auto p-4">
      <div className="flex items-center justify-between mb-6">
        <div>
          <h1 className="text-2xl font-bold text-gray-900 dark:text-gray-50">Quiz App</h1>
          <p className="text-gray-500 dark:text-gray-400 text-sm">Your study folders</p>
        </div>
        <div className="flex items-center gap-2">
          <button
            onClick={() => nav('/settings')}
            className="p-2 text-gray-400 dark:text-gray-500 hover:text-gray-700 dark:hover:text-gray-300 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors"
            title="Settings"
          >
            <Settings size={18} />
          </button>
          <button
            onClick={() => startCreate(null)}
            className="flex items-center gap-1.5 px-3 py-2 text-sm bg-blue-600 text-white rounded-lg hover:bg-blue-700"
          >
            <Plus size={15} /> New Folder
          </button>
        </div>
      </div>

      {creating && (
        <div className="mb-4 p-4 bg-white dark:bg-gray-800 rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm">
          <h2 className="font-semibold text-gray-800 dark:text-gray-100 mb-3">
            {form.parent_id != null ? 'New Subfolder' : 'New Folder'}
          </h2>
          <input
            autoFocus
            placeholder="Folder name"
            value={form.name}
            onChange={e => setForm(f => ({ ...f, name: e.target.value }))}
            className="w-full border border-gray-200 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 placeholder-gray-400 dark:placeholder-gray-500 rounded-lg px-3 py-2 text-sm mb-2 focus:outline-none focus:border-blue-400"
          />
          <input
            placeholder="Description (optional)"
            value={form.description}
            onChange={e => setForm(f => ({ ...f, description: e.target.value }))}
            className="w-full border border-gray-200 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 placeholder-gray-400 dark:placeholder-gray-500 rounded-lg px-3 py-2 text-sm mb-3 focus:outline-none focus:border-blue-400"
          />
          <label className="block text-xs text-gray-500 dark:text-gray-400 mb-1">Parent folder</label>
          <select
            value={form.parent_id ?? ''}
            onChange={e => setForm(f => ({ ...f, parent_id: e.target.value ? Number(e.target.value) : null }))}
            className="w-full border border-gray-200 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 rounded-lg px-3 py-2 text-sm mb-3 focus:outline-none focus:border-blue-400"
          >
            <option value="">(none — top level)</option>
            {folders.map(f => (
              <option key={f.id} value={f.id}>{f.name}</option>
            ))}
          </select>
          <div className="flex gap-2 mb-3">
            {COLORS.map(c => (
              <button
                key={c}
                onClick={() => setForm(f => ({ ...f, color: c }))}
                className={`w-6 h-6 rounded-full border-2 ${form.color === c ? 'border-gray-800 dark:border-white' : 'border-transparent'}`}
                style={{ background: c }}
              />
            ))}
          </div>
          <div className="flex gap-2">
            <button onClick={() => setCreating(false)} className="px-4 py-2 text-sm text-gray-600 dark:text-gray-300 border border-gray-200 dark:border-gray-600 rounded-lg hover:bg-gray-50 dark:hover:bg-gray-700">
              Cancel
            </button>
            <button
              onClick={() => createMut.mutate(form)}
              disabled={!form.name}
              className="px-4 py-2 text-sm bg-blue-600 text-white rounded-lg hover:bg-blue-700 disabled:opacity-50"
            >
              Create
            </button>
          </div>
        </div>
      )}

      {folders.length === 0 && !creating ? (
        <div className="text-center py-16 text-gray-400 dark:text-gray-600">
          <BookOpen size={40} className="mx-auto mb-3 opacity-40" />
          <p>No folders yet. Create one to get started.</p>
        </div>
      ) : (
        <div className="space-y-2">
          {tree.map(renderNode)}
        </div>
      )}
    </div>
  )
}
