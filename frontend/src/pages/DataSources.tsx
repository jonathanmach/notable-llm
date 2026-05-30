import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate, useParams } from 'react-router-dom'
import { api } from '../api/client'
import type { ImportBody } from '../api/client'
import { ArrowLeft, Plus, Trash2, FileJson } from 'lucide-react'

export function DataSources() {
  const { id } = useParams<{ id: string }>()
  const fid = Number(id)
  const qc = useQueryClient()
  const nav = useNavigate()
  const [adding, setAdding] = useState(false)
  const [form, setForm] = useState<ImportBody>({ name: '', description: '', file_path: '' })
  const [error, setError] = useState('')
  const [confirmDelete, setConfirmDelete] = useState<number | null>(null)

  const { data: sources = [] } = useQuery({
    queryKey: ['datasources', fid],
    queryFn: () => api.getDataSources(fid),
  })

  const importMut = useMutation({
    mutationFn: (b: ImportBody) => api.importDataSource(fid, b),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['datasources', fid] })
      setAdding(false)
      setForm({ name: '', description: '', file_path: '' })
      setError('')
    },
    onError: (e: Error) => setError(e.message),
  })

  const deleteMut = useMutation({
    mutationFn: (id: number) => api.deleteDataSource(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['datasources', fid] })
      setConfirmDelete(null)
    },
  })

  const inputCls = 'w-full border border-gray-200 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 placeholder-gray-400 dark:placeholder-gray-500 rounded-lg px-3 py-2 text-sm focus:outline-none focus:border-blue-400'

  return (
    <div className="max-w-2xl mx-auto p-4">
      <div className="flex items-center gap-3 mb-6">
        <button onClick={() => nav(`/folders/${fid}`)} className="p-2 text-gray-500 dark:text-gray-400 hover:text-gray-800 dark:hover:text-gray-200">
          <ArrowLeft size={18} />
        </button>
        <div className="flex-1">
          <h1 className="text-xl font-bold text-gray-900 dark:text-gray-50">Data Sources</h1>
          <p className="text-gray-500 dark:text-gray-400 text-sm">Import question sets from local JSON files</p>
        </div>
        <button onClick={() => setAdding(true)}
          className="flex items-center gap-1.5 px-3 py-2 text-sm bg-blue-600 text-white rounded-lg hover:bg-blue-700">
          <Plus size={15} /> Import
        </button>
      </div>

      {adding && (
        <div className="mb-4 p-4 bg-white dark:bg-gray-800 rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm">
          <h2 className="font-semibold text-gray-800 dark:text-gray-100 mb-3">Import JSON file</h2>
          <input autoFocus placeholder="Name" value={form.name} onChange={e => setForm(f => ({ ...f, name: e.target.value }))} className={`${inputCls} mb-2`} />
          <input placeholder="Description (optional)" value={form.description} onChange={e => setForm(f => ({ ...f, description: e.target.value }))} className={`${inputCls} mb-2`} />
          <input placeholder="File path (e.g. /home/pi/dev/gcp-ace.../data.json)" value={form.file_path} onChange={e => setForm(f => ({ ...f, file_path: e.target.value }))} className={`${inputCls} mb-3 font-mono`} />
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

      {sources.length === 0 && !adding ? (
        <div className="text-center py-16 text-gray-400 dark:text-gray-600">
          <FileJson size={40} className="mx-auto mb-3 opacity-40" />
          <p>No data sources yet.</p>
        </div>
      ) : (
        <div className="space-y-2">
          {sources.map(s => (
            <div key={s.id} className="bg-white dark:bg-gray-800 rounded-xl border border-gray-200 dark:border-gray-700 overflow-hidden">
              <div className="flex items-center gap-3 p-4">
                <FileJson size={20} className="text-blue-500 flex-shrink-0" />
                <div className="flex-1 min-w-0">
                  <p className="font-semibold text-gray-800 dark:text-gray-100">{s.name}</p>
                  <p className="text-xs text-gray-400 dark:text-gray-500 font-mono truncate">{s.file_path}</p>
                  <p className="text-xs text-gray-500 dark:text-gray-400 mt-0.5">{s.question_count} questions</p>
                </div>
                <button onClick={() => setConfirmDelete(confirmDelete === s.id ? null : s.id)}
                  className="p-1.5 text-gray-300 dark:text-gray-600 hover:text-red-500 transition-colors">
                  <Trash2 size={14} />
                </button>
              </div>
              {confirmDelete === s.id && (
                <div className="flex items-center justify-between gap-3 px-4 py-2.5 bg-red-50 dark:bg-red-900/20 border-t border-red-100 dark:border-red-800">
                  <p className="text-sm text-red-700 dark:text-red-400">Delete this data source and all its questions?</p>
                  <div className="flex gap-2 flex-shrink-0">
                    <button onClick={() => setConfirmDelete(null)}
                      className="px-3 py-1 text-xs text-gray-600 dark:text-gray-300 border border-gray-200 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 hover:bg-gray-50 dark:hover:bg-gray-600">Cancel</button>
                    <button onClick={() => deleteMut.mutate(s.id)} disabled={deleteMut.isPending}
                      className="px-3 py-1 text-xs text-white bg-red-600 rounded-lg hover:bg-red-700 disabled:opacity-50">
                      {deleteMut.isPending ? 'Deleting…' : 'Delete'}
                    </button>
                  </div>
                </div>
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
