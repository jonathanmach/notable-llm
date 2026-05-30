import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router-dom'
import { api } from '../api/client'
import type { Folder } from '../api/client'
import { Plus, ChevronRight, BookOpen, Settings } from 'lucide-react'

const COLORS = ['#3b82f6', '#10b981', '#f59e0b', '#ef4444', '#8b5cf6', '#06b6d4', '#f97316']

export function Home() {
  const qc = useQueryClient()
  const nav = useNavigate()
  const [creating, setCreating] = useState(false)
  const [form, setForm] = useState({ name: '', description: '', color: COLORS[0] })

  const { data: folders = [] } = useQuery({ queryKey: ['folders'], queryFn: api.getFolders })

  const createMut = useMutation({
    mutationFn: (f: Partial<Folder>) => api.createFolder(f),
    onSuccess: () => { qc.invalidateQueries({ queryKey: ['folders'] }); setCreating(false); setForm({ name: '', description: '', color: COLORS[0] }) },
  })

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
            onClick={() => setCreating(true)}
            className="flex items-center gap-1.5 px-3 py-2 text-sm bg-blue-600 text-white rounded-lg hover:bg-blue-700"
          >
            <Plus size={15} /> New Folder
          </button>
        </div>
      </div>

      {creating && (
        <div className="mb-4 p-4 bg-white dark:bg-gray-800 rounded-xl border border-gray-200 dark:border-gray-700 shadow-sm">
          <h2 className="font-semibold text-gray-800 dark:text-gray-100 mb-3">New Folder</h2>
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
          {folders.map(f => (
            <div
              key={f.id}
              onClick={() => nav(`/folders/${f.id}`)}
              className="flex items-center gap-3 p-4 bg-white dark:bg-gray-800 rounded-xl border border-gray-200 dark:border-gray-700 hover:border-blue-300 dark:hover:border-blue-600 hover:shadow-sm cursor-pointer group transition-all"
            >
              <div className="w-10 h-10 rounded-full flex items-center justify-center text-white text-lg font-bold flex-shrink-0"
                style={{ background: f.color || '#3b82f6' }}>
                {f.name[0]?.toUpperCase()}
              </div>
              <div className="flex-1 min-w-0">
                <p className="font-semibold text-gray-800 dark:text-gray-100">{f.name}</p>
                {f.description && <p className="text-sm text-gray-500 dark:text-gray-400 truncate">{f.description}</p>}
              </div>
              <ChevronRight size={16} className="text-gray-400 group-hover:text-blue-500 transition-colors" />
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
