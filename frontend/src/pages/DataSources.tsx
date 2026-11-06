import { useMemo, useState, type ReactElement } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate, useParams } from 'react-router-dom'
import { api } from '../api/client'
import type { DataSource, DataSourceFolder, ImportBody } from '../api/client'
import {
  ArrowLeft, Plus, Trash2, FileJson, ChevronDown, ChevronRight,
  Folder as FolderIcon, FolderOpen, MoreVertical, Pencil, FolderInput, FolderPlus,
} from 'lucide-react'

const EXPANDED_KEY_PREFIX = 'datasource_expanded_'

interface TreeGroup {
  folder: DataSourceFolder
  children: TreeGroup[]
  leaves: DataSource[]
  depth: number
}

interface RootTree {
  groups: TreeGroup[]
  leaves: DataSource[]
}

function buildTree(folders: DataSourceFolder[], sources: DataSource[]): RootTree {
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

function aggregateCount(g: TreeGroup): number {
  return g.leaves.reduce((acc, l) => acc + (l.question_count || 0), 0)
    + g.children.reduce((acc, c) => acc + aggregateCount(c), 0)
}

function loadExpanded(fid: number): Set<number> {
  try {
    const raw = localStorage.getItem(EXPANDED_KEY_PREFIX + fid)
    if (!raw) return new Set()
    return new Set(JSON.parse(raw) as number[])
  } catch {
    return new Set()
  }
}

type Action =
  | { kind: 'rename-folder'; folder: DataSourceFolder }
  | { kind: 'move-folder'; folder: DataSourceFolder }
  | { kind: 'delete-folder'; folder: DataSourceFolder }
  | { kind: 'rename-source'; source: DataSource }
  | { kind: 'move-source'; source: DataSource }

export function DataSources() {
  const { id } = useParams<{ id: string }>()
  const fid = Number(id)
  const qc = useQueryClient()
  const nav = useNavigate()

  const [adding, setAdding] = useState(false)
  const [creatingFolder, setCreatingFolder] = useState(false)
  const [form, setForm] = useState<ImportBody>({ name: '', description: '', file_path: '', parent_id: null })
  const [folderForm, setFolderForm] = useState<{ name: string; description: string; parent_id: number | null }>({
    name: '', description: '', parent_id: null,
  })
  const [error, setError] = useState('')
  const [confirmDeleteSource, setConfirmDeleteSource] = useState<number | null>(null)
  const [expanded, setExpanded] = useState<Set<number>>(() => loadExpanded(fid))
  const [openMenu, setOpenMenu] = useState<string | null>(null)
  const [action, setAction] = useState<Action | null>(null)
  const [renameValue, setRenameValue] = useState('')
  const [moveTarget, setMoveTarget] = useState<number | null>(null)
  const [deleteCascade, setDeleteCascade] = useState(false)

  const { data: sources = [] } = useQuery({
    queryKey: ['datasources', fid],
    queryFn: () => api.getDataSources(fid),
  })
  const { data: folders = [] } = useQuery({
    queryKey: ['datasource-folders', fid],
    queryFn: () => api.getDataSourceFolders(fid),
  })

  const tree = useMemo(() => buildTree(folders, sources), [folders, sources])

  const toggleExpanded = (id: number) => {
    setExpanded(prev => {
      const next = new Set(prev)
      if (next.has(id)) next.delete(id)
      else next.add(id)
      localStorage.setItem(EXPANDED_KEY_PREFIX + fid, JSON.stringify([...next]))
      return next
    })
  }

  const invalidate = () => {
    qc.invalidateQueries({ queryKey: ['datasources', fid] })
    qc.invalidateQueries({ queryKey: ['datasource-folders', fid] })
  }

  const importMut = useMutation({
    mutationFn: (b: ImportBody) => api.importDataSource(fid, b),
    onSuccess: () => {
      invalidate()
      setAdding(false)
      setForm({ name: '', description: '', file_path: '', parent_id: null })
      setError('')
    },
    onError: (e: Error) => setError(e.message),
  })

  const createFolderMut = useMutation({
    mutationFn: () => api.createDataSourceFolder(fid, {
      name: folderForm.name,
      description: folderForm.description,
      parent_id: folderForm.parent_id ?? undefined,
    }),
    onSuccess: (created) => {
      invalidate()
      setCreatingFolder(false)
      if (created?.parent_id != null) {
        setExpanded(prev => {
          const next = new Set(prev).add(created.parent_id as number)
          localStorage.setItem(EXPANDED_KEY_PREFIX + fid, JSON.stringify([...next]))
          return next
        })
      }
      setFolderForm({ name: '', description: '', parent_id: null })
    },
  })

  const deleteSourceMut = useMutation({
    mutationFn: (id: number) => api.deleteDataSource(id),
    onSuccess: () => { invalidate(); setConfirmDeleteSource(null) },
  })

  const renameSourceMut = useMutation({
    mutationFn: ({ id, name }: { id: number; name: string }) => api.updateDataSource(id, { name }),
    onSuccess: () => { invalidate(); closeAction() },
  })

  const moveSourceMut = useMutation({
    mutationFn: ({ id, target }: { id: number; target: number | null }) =>
      target == null
        ? api.updateDataSource(id, { clear_folder: true })
        : api.updateDataSource(id, { data_source_folder_id: target }),
    onSuccess: () => { invalidate(); closeAction() },
  })

  const renameFolderMut = useMutation({
    mutationFn: ({ id, name }: { id: number; name: string }) => api.updateDataSourceFolder(id, { name }),
    onSuccess: () => { invalidate(); closeAction() },
  })

  const moveFolderMut = useMutation({
    mutationFn: ({ id, target }: { id: number; target: number | null }) =>
      target == null
        ? api.updateDataSourceFolder(id, { clear_parent: true })
        : api.updateDataSourceFolder(id, { parent_id: target }),
    onSuccess: () => { invalidate(); closeAction() },
  })

  const deleteFolderMut = useMutation({
    mutationFn: ({ id, cascade }: { id: number; cascade: boolean }) =>
      api.deleteDataSourceFolder(id, cascade),
    onSuccess: () => { invalidate(); closeAction() },
    onError: (e: Error) => setError(e.message),
  })

  const closeAction = () => {
    setAction(null)
    setRenameValue('')
    setMoveTarget(null)
    setDeleteCascade(false)
    setError('')
  }

  const inputCls = 'w-full border border-gray-200 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 placeholder-gray-400 dark:placeholder-gray-500 rounded-lg px-3 py-2 text-sm focus:outline-none focus:border-blue-400'
  const selectCls = inputCls

  // All folders (flat) — used in dropdown selectors.
  const allFolders = folders

  // Valid folder move targets excluding the folder itself + its descendants.
  const validFolderTargets = (f: DataSourceFolder): DataSourceFolder[] => {
    const invalid = new Set<number>()
    invalid.add(f.id)
    const collectDesc = (parentId: number) => {
      for (const other of folders) {
        if (other.parent_id === parentId && !invalid.has(other.id)) {
          invalid.add(other.id)
          collectDesc(other.id)
        }
      }
    }
    collectDesc(f.id)
    return folders.filter(g => !invalid.has(g.id))
  }

  const renderGroup = (g: TreeGroup): ReactElement => {
    const isOpen = expanded.has(g.folder.id)
    const menuKey = `f-${g.folder.id}`
    const totalQ = aggregateCount(g)
    return (
      <div key={`f-${g.folder.id}`}>
        <div
          className="flex items-center gap-2 p-3 bg-white dark:bg-gray-800 rounded-xl border border-gray-200 dark:border-gray-700 group transition-all"
          style={{ marginLeft: g.depth * 16 }}
        >
          <button
            onClick={() => toggleExpanded(g.folder.id)}
            className="p-0.5 text-gray-400 dark:text-gray-500 hover:text-gray-700 dark:hover:text-gray-300"
            title={isOpen ? 'Collapse' : 'Expand'}
          >
            {isOpen ? <ChevronDown size={16} /> : <ChevronRight size={16} />}
          </button>
          {isOpen
            ? <FolderOpen size={20} className="text-amber-500 flex-shrink-0" />
            : <FolderIcon size={20} className="text-amber-500 flex-shrink-0" />}
          <div className="flex-1 min-w-0">
            <p className="text-sm font-semibold text-gray-800 dark:text-gray-100 truncate">{g.folder.name}</p>
            <p className="text-xs text-gray-400 dark:text-gray-500">
              {g.children.length + g.leaves.length} items · {totalQ} questions
            </p>
          </div>
          <button
            onClick={() => {
              setFolderForm({ name: '', description: '', parent_id: g.folder.id })
              setCreatingFolder(true)
            }}
            className="p-1.5 text-gray-300 dark:text-gray-600 hover:text-blue-500 transition-colors opacity-0 group-hover:opacity-100"
            title="New subfolder"
          >
            <FolderPlus size={14} />
          </button>
          <div className="relative">
            <button
              onClick={() => setOpenMenu(openMenu === menuKey ? null : menuKey)}
              className="p-1.5 text-gray-300 dark:text-gray-600 hover:text-gray-600 dark:hover:text-gray-300 transition-colors"
            >
              <MoreVertical size={14} />
            </button>
            {openMenu === menuKey && (
              <>
                <div className="fixed inset-0 z-10" onClick={() => setOpenMenu(null)} />
                <div className="absolute right-0 top-8 z-20 w-40 bg-white dark:bg-gray-800 rounded-xl shadow-lg border border-gray-200 dark:border-gray-700 py-1 overflow-hidden">
                  <button
                    onClick={() => { setOpenMenu(null); setRenameValue(g.folder.name); setAction({ kind: 'rename-folder', folder: g.folder }) }}
                    className="w-full flex items-center gap-2 px-3 py-2 text-sm text-gray-700 dark:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-700"
                  >
                    <Pencil size={13} /> Rename
                  </button>
                  <button
                    onClick={() => { setOpenMenu(null); setMoveTarget(g.folder.parent_id ?? null); setAction({ kind: 'move-folder', folder: g.folder }) }}
                    className="w-full flex items-center gap-2 px-3 py-2 text-sm text-gray-700 dark:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-700"
                  >
                    <FolderInput size={13} /> Move…
                  </button>
                  <button
                    onClick={() => { setOpenMenu(null); setDeleteCascade(false); setAction({ kind: 'delete-folder', folder: g.folder }) }}
                    className="w-full flex items-center gap-2 px-3 py-2 text-sm text-red-600 dark:text-red-400 hover:bg-red-50 dark:hover:bg-red-900/20"
                  >
                    <Trash2 size={13} /> Delete
                  </button>
                </div>
              </>
            )}
          </div>
        </div>
        {isOpen && (g.children.length > 0 || g.leaves.length > 0) && (
          <div className="mt-2 space-y-2">
            {g.children.map(renderGroup)}
            {g.leaves.map(l => renderLeaf(l, g.depth + 1))}
          </div>
        )}
      </div>
    )
  }

  const renderLeaf = (s: DataSource, depth: number): ReactElement => {
    const menuKey = `s-${s.id}`
    return (
      <div key={`s-${s.id}`} className="bg-white dark:bg-gray-800 rounded-xl border border-gray-200 dark:border-gray-700 overflow-hidden"
        style={{ marginLeft: depth * 16 }}
      >
        <div className="flex items-center gap-3 p-3">
          <div className="w-4" />
          <FileJson size={18} className="text-blue-500 flex-shrink-0" />
          <div className="flex-1 min-w-0">
            <p className="text-sm font-semibold text-gray-800 dark:text-gray-100 truncate">{s.name}</p>
            <p className="text-xs text-gray-400 dark:text-gray-500">{s.question_count} questions</p>
          </div>
          <div className="relative">
            <button
              onClick={() => setOpenMenu(openMenu === menuKey ? null : menuKey)}
              className="p-1.5 text-gray-300 dark:text-gray-600 hover:text-gray-600 dark:hover:text-gray-300 transition-colors"
            >
              <MoreVertical size={14} />
            </button>
            {openMenu === menuKey && (
              <>
                <div className="fixed inset-0 z-10" onClick={() => setOpenMenu(null)} />
                <div className="absolute right-0 top-8 z-20 w-40 bg-white dark:bg-gray-800 rounded-xl shadow-lg border border-gray-200 dark:border-gray-700 py-1 overflow-hidden">
                  <button
                    onClick={() => { setOpenMenu(null); setRenameValue(s.name); setAction({ kind: 'rename-source', source: s }) }}
                    className="w-full flex items-center gap-2 px-3 py-2 text-sm text-gray-700 dark:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-700"
                  >
                    <Pencil size={13} /> Rename
                  </button>
                  <button
                    onClick={() => { setOpenMenu(null); setMoveTarget(s.data_source_folder_id ?? null); setAction({ kind: 'move-source', source: s }) }}
                    className="w-full flex items-center gap-2 px-3 py-2 text-sm text-gray-700 dark:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-700"
                  >
                    <FolderInput size={13} /> Move…
                  </button>
                  <button
                    onClick={() => { setOpenMenu(null); setConfirmDeleteSource(s.id) }}
                    className="w-full flex items-center gap-2 px-3 py-2 text-sm text-red-600 dark:text-red-400 hover:bg-red-50 dark:hover:bg-red-900/20"
                  >
                    <Trash2 size={13} /> Delete
                  </button>
                </div>
              </>
            )}
          </div>
        </div>
        {confirmDeleteSource === s.id && (
          <div className="flex items-center justify-between gap-3 px-4 py-2.5 bg-red-50 dark:bg-red-900/20 border-t border-red-100 dark:border-red-800">
            <p className="text-sm text-red-700 dark:text-red-400">Delete this data source and all its questions?</p>
            <div className="flex gap-2 flex-shrink-0">
              <button onClick={() => setConfirmDeleteSource(null)}
                className="px-3 py-1 text-xs text-gray-600 dark:text-gray-300 border border-gray-200 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 hover:bg-gray-50 dark:hover:bg-gray-600">Cancel</button>
              <button onClick={() => deleteSourceMut.mutate(s.id)} disabled={deleteSourceMut.isPending}
                className="px-3 py-1 text-xs text-white bg-red-600 rounded-lg hover:bg-red-700 disabled:opacity-50">
                {deleteSourceMut.isPending ? 'Deleting…' : 'Delete'}
              </button>
            </div>
          </div>
        )}
      </div>
    )
  }

  return (
    <div className="max-w-2xl mx-auto p-4">
      <div className="flex items-center gap-3 mb-6">
        <button onClick={() => nav(`/folders/${fid}`)} className="p-2 text-gray-500 dark:text-gray-400 hover:text-gray-800 dark:hover:text-gray-200">
          <ArrowLeft size={18} />
        </button>
        <div className="flex-1">
          <h1 className="text-xl font-bold text-gray-900 dark:text-gray-50">Data Sources</h1>
          <p className="text-gray-500 dark:text-gray-400 text-sm">Organize sources into folders</p>
        </div>
        <button
          onClick={() => { setFolderForm({ name: '', description: '', parent_id: null }); setCreatingFolder(true) }}
          className="flex items-center gap-1.5 px-3 py-2 text-sm border border-gray-200 dark:border-gray-600 text-gray-700 dark:text-gray-200 rounded-lg hover:bg-gray-50 dark:hover:bg-gray-700"
        >
          <FolderPlus size={15} /> New folder
        </button>
        <button
          onClick={() => { setForm({ name: '', description: '', file_path: '', parent_id: null }); setAdding(true) }}
          className="flex items-center gap-1.5 px-3 py-2 text-sm bg-blue-600 text-white rounded-lg hover:bg-blue-700"
        >
          <Plus size={15} /> Import
        </button>
      </div>

      {creatingFolder && (
        <div className="mb-4 p-4 bg-white dark:bg-gray-800 rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm">
          <h2 className="font-semibold text-gray-800 dark:text-gray-100 mb-3">
            {folderForm.parent_id != null ? 'New Subfolder' : 'New Folder'}
          </h2>
          <input autoFocus placeholder="Name" value={folderForm.name}
            onChange={e => setFolderForm(f => ({ ...f, name: e.target.value }))}
            className={`${inputCls} mb-2`} />
          <input placeholder="Description (optional)" value={folderForm.description}
            onChange={e => setFolderForm(f => ({ ...f, description: e.target.value }))}
            className={`${inputCls} mb-2`} />
          <label className="block text-xs text-gray-500 dark:text-gray-400 mb-1">Parent folder</label>
          <select value={folderForm.parent_id ?? ''}
            onChange={e => setFolderForm(f => ({ ...f, parent_id: e.target.value ? Number(e.target.value) : null }))}
            className={`${selectCls} mb-3`}
          >
            <option value="">(none — top level)</option>
            {allFolders.map(f => <option key={f.id} value={f.id}>{f.name}</option>)}
          </select>
          <div className="flex gap-2">
            <button onClick={() => setCreatingFolder(false)}
              className="px-4 py-2 text-sm text-gray-600 dark:text-gray-300 border border-gray-200 dark:border-gray-600 rounded-lg hover:bg-gray-50 dark:hover:bg-gray-700">Cancel</button>
            <button onClick={() => createFolderMut.mutate()} disabled={!folderForm.name || createFolderMut.isPending}
              className="px-4 py-2 text-sm bg-blue-600 text-white rounded-lg hover:bg-blue-700 disabled:opacity-50">
              {createFolderMut.isPending ? 'Creating…' : 'Create'}
            </button>
          </div>
        </div>
      )}

      {adding && (
        <div className="mb-4 p-4 bg-white dark:bg-gray-800 rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm">
          <h2 className="font-semibold text-gray-800 dark:text-gray-100 mb-3">Import JSON file</h2>
          <input autoFocus placeholder="Name" value={form.name}
            onChange={e => setForm(f => ({ ...f, name: e.target.value }))}
            className={`${inputCls} mb-2`} />
          <input placeholder="Description (optional)" value={form.description}
            onChange={e => setForm(f => ({ ...f, description: e.target.value }))}
            className={`${inputCls} mb-2`} />
          <input placeholder="File path (e.g. /home/pi/dev/gcp-ace.../data.json)" value={form.file_path}
            onChange={e => setForm(f => ({ ...f, file_path: e.target.value }))}
            className={`${inputCls} mb-2 font-mono`} />
          <label className="block text-xs text-gray-500 dark:text-gray-400 mb-1">Location</label>
          <select value={form.parent_id ?? ''}
            onChange={e => setForm(f => ({ ...f, parent_id: e.target.value ? Number(e.target.value) : null }))}
            className={`${selectCls} mb-3`}
          >
            <option value="">(root)</option>
            {allFolders.map(f => <option key={f.id} value={f.id}>{f.name}</option>)}
          </select>
          {error && <p className="text-red-500 text-sm mb-2">{error}</p>}
          <div className="flex gap-2">
            <button onClick={() => { setAdding(false); setError('') }}
              className="px-4 py-2 text-sm text-gray-600 dark:text-gray-300 border border-gray-200 dark:border-gray-600 rounded-lg hover:bg-gray-50 dark:hover:bg-gray-700">Cancel</button>
            <button onClick={() => importMut.mutate(form)} disabled={!form.name || !form.file_path || importMut.isPending}
              className="px-4 py-2 text-sm bg-blue-600 text-white rounded-lg hover:bg-blue-700 disabled:opacity-50">
              {importMut.isPending ? 'Importing…' : 'Import'}
            </button>
          </div>
        </div>
      )}

      {/* Rename dialog */}
      {action && (action.kind === 'rename-folder' || action.kind === 'rename-source') && (
        <div className="mb-4 p-4 bg-white dark:bg-gray-800 border border-blue-300 dark:border-blue-600 rounded-xl">
          <p className="text-sm font-semibold text-gray-800 dark:text-gray-100 mb-2">Rename</p>
          <div className="flex gap-2">
            <input autoFocus value={renameValue}
              onChange={e => setRenameValue(e.target.value)}
              onKeyDown={e => {
                if (e.key === 'Enter' && renameValue.trim()) {
                  if (action.kind === 'rename-folder') renameFolderMut.mutate({ id: action.folder.id, name: renameValue.trim() })
                  else renameSourceMut.mutate({ id: action.source.id, name: renameValue.trim() })
                }
                if (e.key === 'Escape') closeAction()
              }}
              className={inputCls} />
            <button onClick={closeAction}
              className="px-4 py-2 text-sm text-gray-600 dark:text-gray-300 border border-gray-200 dark:border-gray-600 rounded-lg hover:bg-gray-50 dark:hover:bg-gray-700">Cancel</button>
            <button
              onClick={() => {
                if (action.kind === 'rename-folder') renameFolderMut.mutate({ id: action.folder.id, name: renameValue.trim() })
                else renameSourceMut.mutate({ id: action.source.id, name: renameValue.trim() })
              }}
              disabled={!renameValue.trim()}
              className="px-4 py-2 text-sm bg-blue-600 text-white rounded-lg hover:bg-blue-700 disabled:opacity-50"
            >Save</button>
          </div>
        </div>
      )}

      {/* Move dialog */}
      {action && (action.kind === 'move-folder' || action.kind === 'move-source') && (
        <div className="mb-4 p-4 bg-white dark:bg-gray-800 border border-blue-300 dark:border-blue-600 rounded-xl">
          <p className="text-sm font-semibold text-gray-800 dark:text-gray-100 mb-2">Move to…</p>
          <select value={moveTarget ?? ''} onChange={e => setMoveTarget(e.target.value ? Number(e.target.value) : null)}
            className={`${selectCls} mb-3`}
          >
            <option value="">(root)</option>
            {(action.kind === 'move-folder'
              ? validFolderTargets(action.folder)
              : allFolders
            ).map(f => <option key={f.id} value={f.id}>{f.name}</option>)}
          </select>
          <div className="flex justify-end gap-2">
            <button onClick={closeAction}
              className="px-4 py-2 text-sm text-gray-600 dark:text-gray-300 border border-gray-200 dark:border-gray-600 rounded-lg hover:bg-gray-50 dark:hover:bg-gray-700">Cancel</button>
            <button
              onClick={() => {
                if (action.kind === 'move-folder') moveFolderMut.mutate({ id: action.folder.id, target: moveTarget })
                else moveSourceMut.mutate({ id: action.source.id, target: moveTarget })
              }}
              className="px-4 py-2 text-sm bg-blue-600 text-white rounded-lg hover:bg-blue-700"
            >Move</button>
          </div>
        </div>
      )}

      {/* Delete folder confirmation */}
      {action && action.kind === 'delete-folder' && (
        <div className="mb-4 p-4 bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800 rounded-xl">
          <p className="text-sm font-semibold text-red-800 dark:text-red-300 mb-1">Delete “{action.folder.name}”?</p>
          <p className="text-xs text-red-600 dark:text-red-400 mb-3">
            {deleteCascade
              ? 'This will also delete every subfolder and data source (and their questions) inside it.'
              : 'This will only delete the folder itself. Non-empty folders cannot be deleted without cascade.'}
          </p>
          <label className="flex items-center gap-2 mb-3 cursor-pointer">
            <input type="checkbox" checked={deleteCascade} onChange={e => setDeleteCascade(e.target.checked)} className="rounded" />
            <span className="text-sm text-red-700 dark:text-red-400">Delete contents too (cascade)</span>
          </label>
          {error && <p className="text-red-500 text-sm mb-2">{error}</p>}
          <div className="flex justify-end gap-2">
            <button onClick={closeAction}
              className="px-4 py-2 text-sm text-gray-600 dark:text-gray-300 border border-gray-200 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-800 hover:bg-gray-50 dark:hover:bg-gray-700">Cancel</button>
            <button
              onClick={() => deleteFolderMut.mutate({ id: action.folder.id, cascade: deleteCascade })}
              disabled={deleteFolderMut.isPending}
              className="px-4 py-2 text-sm text-white bg-red-600 rounded-lg hover:bg-red-700 disabled:opacity-50"
            >{deleteFolderMut.isPending ? 'Deleting…' : 'Delete'}</button>
          </div>
        </div>
      )}

      {sources.length === 0 && folders.length === 0 && !adding && !creatingFolder ? (
        <div className="text-center py-16 text-gray-400 dark:text-gray-600">
          <FileJson size={40} className="mx-auto mb-3 opacity-40" />
          <p>No data sources yet.</p>
        </div>
      ) : (
        <div className="space-y-2">
          {tree.groups.map(renderGroup)}
          {tree.leaves.map(l => renderLeaf(l, 0))}
        </div>
      )}
    </div>
  )
}
