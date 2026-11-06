import { useState } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '../api/client'
import type { QuizWithStats, ActiveAttempt } from '../api/client'
import {
  ArrowLeft, Plus, Trash2, BarChart2, Play, RotateCcw,
  Clock, Database, ChevronDown, ChevronUp, Zap, MoreVertical, BookMarked, Pencil, FolderInput,
} from 'lucide-react'
import { LineChart, Line, XAxis, YAxis, Tooltip, ResponsiveContainer } from 'recharts'
import { SwipeToDismiss } from '../components/SwipeToDismiss'

const modeColor: Record<string, string> = {
  practice: 'bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400',
  exam: 'bg-orange-100 text-orange-700 dark:bg-orange-900/30 dark:text-orange-400',
  review: 'bg-purple-100 text-purple-700 dark:bg-purple-900/30 dark:text-purple-400',
}

export function FolderDetail() {
  const { id } = useParams<{ id: string }>()
  const fid = Number(id)
  const nav = useNavigate()
  const qc = useQueryClient()

  const [showDataSources, setShowDataSources] = useState(false)
  const [showAnalytics, setShowAnalytics] = useState(false)
  const [showQuizzes, setShowQuizzes] = useState(false)
  const [confirmDeleteQuiz, setConfirmDeleteQuiz] = useState<number | null>(null)
  const [menuOpen, setMenuOpen] = useState(false)
  const [confirmDeleteFolder, setConfirmDeleteFolder] = useState(false)
  const [renaming, setRenaming] = useState(false)
  const [renameValue, setRenameValue] = useState('')
  const [moving, setMoving] = useState(false)

  const { data: folders = [] } = useQuery({ queryKey: ['folders'], queryFn: api.getFolders })
  const folder = folders.find(f => f.id === fid)

  const { data: active = [] } = useQuery({
    queryKey: ['active-attempts', fid],
    queryFn: () => api.getActiveAttempts(fid),
    refetchInterval: 30_000,
  })

  const { data: quizzes = [] } = useQuery({
    queryKey: ['quizzes', fid],
    queryFn: () => api.getQuizzes(fid),
  })

  const { data: sources = [] } = useQuery({
    queryKey: ['datasources', fid],
    queryFn: () => api.getDataSources(fid),
  })

  const { data: analytics } = useQuery({
    queryKey: ['analytics', fid],
    queryFn: () => api.getFolderAnalytics(fid),
    enabled: showAnalytics,
  })

  const playMut = useMutation({
    mutationFn: (quizId: number) => api.playQuiz(quizId),
    onSuccess: (attempt) => nav(`/attempts/${attempt.id}`),
  })

  const retakeMut = useMutation({
    mutationFn: (quizId: number) => api.retakeQuiz(quizId),
    onSuccess: (attempt) => nav(`/attempts/${attempt.id}`),
  })

  const deleteQuizMut = useMutation({
    mutationFn: (id: number) => api.deleteQuiz(id),
    onSuccess: () => { qc.invalidateQueries({ queryKey: ['quizzes', fid] }); setConfirmDeleteQuiz(null) },
  })

  const deleteSourceMut = useMutation({
    mutationFn: (id: number) => api.deleteDataSource(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['datasources', fid] }),
  })

  const deleteFolderMut = useMutation({
    mutationFn: () => api.deleteFolder(fid),
    onSuccess: () => { qc.invalidateQueries({ queryKey: ['folders'] }); nav('/') },
  })

  const renameFolderMut = useMutation({
    mutationFn: (name: string) => api.updateFolder(fid, { name }),
    onSuccess: () => { qc.invalidateQueries({ queryKey: ['folders'] }); setRenaming(false) },
  })

  const moveFolderMut = useMutation({
    mutationFn: (parent_id: number | null) => api.updateFolder(fid, { parent_id }),
    onSuccess: () => { qc.invalidateQueries({ queryKey: ['folders'] }); setMoving(false) },
  })

  // Descendants of this folder are invalid move targets (would create cycle).
  const invalidTargets = new Set<number>()
  const collectDesc = (parentId: number) => {
    for (const f of folders) {
      if (f.parent_id === parentId && !invalidTargets.has(f.id)) {
        invalidTargets.add(f.id)
        collectDesc(f.id)
      }
    }
  }
  collectDesc(fid)
  invalidTargets.add(fid)
  const moveTargets = folders.filter(f => !invalidTargets.has(f.id))

  const abandonMut = useMutation({
    mutationFn: (attemptId: number) => api.deleteAttempt(attemptId),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['active-attempts', fid] }),
  })

  const pct = (score: number, total: number) =>
    total > 0 ? Math.round((score / total) * 100) : 0

  return (
    <div className="max-w-2xl mx-auto p-4 space-y-5">
      {/* Header */}
      <div className="flex items-center gap-3">
        <button onClick={() => nav('/')} className="p-2 text-gray-500 dark:text-gray-400 hover:text-gray-800 dark:hover:text-gray-200">
          <ArrowLeft size={18} />
        </button>
        <div className="flex items-center gap-2 flex-1">
          {folder && (
            <div className="w-8 h-8 rounded-full flex items-center justify-center text-white font-bold text-sm flex-shrink-0"
              style={{ background: folder.color || '#3b82f6' }}>
              {folder.name[0]?.toUpperCase()}
            </div>
          )}
          <div>
            <h1 className="text-xl font-bold text-gray-900 dark:text-gray-50 leading-tight">{folder?.name ?? '…'}</h1>
            {folder?.description && <p className="text-xs text-gray-400 dark:text-gray-500">{folder.description}</p>}
          </div>
        </div>
        {/* ⋯ menu */}
        <div className="relative">
          <button
            onClick={() => setMenuOpen(v => !v)}
            className="p-2 text-gray-400 dark:text-gray-500 hover:text-gray-700 dark:hover:text-gray-300 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors"
          >
            <MoreVertical size={18} />
          </button>
          {menuOpen && (
            <>
              <div className="fixed inset-0 z-10" onClick={() => setMenuOpen(false)} />
              <div className="absolute right-0 top-9 z-20 w-44 bg-white dark:bg-gray-800 rounded-xl shadow-lg border border-gray-200 dark:border-gray-700 py-1 overflow-hidden">
                <button
                  onClick={() => { setMenuOpen(false); setRenameValue(folder?.name ?? ''); setRenaming(true) }}
                  className="w-full flex items-center gap-2 px-4 py-2.5 text-sm text-gray-700 dark:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors"
                >
                  <Pencil size={14} /> Rename folder
                </button>
                <button
                  onClick={() => { setMenuOpen(false); setMoving(true) }}
                  className="w-full flex items-center gap-2 px-4 py-2.5 text-sm text-gray-700 dark:text-gray-200 hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors"
                >
                  <FolderInput size={14} /> Move folder…
                </button>
                <button
                  onClick={() => { setMenuOpen(false); setConfirmDeleteFolder(true) }}
                  className="w-full flex items-center gap-2 px-4 py-2.5 text-sm text-red-600 dark:text-red-400 hover:bg-red-50 dark:hover:bg-red-900/20 transition-colors"
                >
                  <Trash2 size={14} /> Delete folder
                </button>
              </div>
            </>
          )}
        </div>
      </div>

      {/* Rename folder */}
      {renaming && (
        <div className="bg-white dark:bg-gray-800 border border-blue-300 dark:border-blue-600 rounded-xl p-4">
          <p className="text-sm font-semibold text-gray-800 dark:text-gray-100 mb-2">Rename folder</p>
          <div className="flex gap-2">
            <input
              autoFocus
              value={renameValue}
              onChange={e => setRenameValue(e.target.value)}
              onKeyDown={e => {
                if (e.key === 'Enter' && renameValue.trim()) renameFolderMut.mutate(renameValue.trim())
                if (e.key === 'Escape') setRenaming(false)
              }}
              className="flex-1 min-w-0 border border-gray-200 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 rounded-lg px-3 py-2 text-sm focus:outline-none focus:border-blue-400"
            />
            <button
              onClick={() => setRenaming(false)}
              className="px-4 py-2 text-sm text-gray-600 dark:text-gray-300 border border-gray-200 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-800 hover:bg-gray-50 dark:hover:bg-gray-700"
            >
              Cancel
            </button>
            <button
              onClick={() => renameFolderMut.mutate(renameValue.trim())}
              disabled={!renameValue.trim() || renameFolderMut.isPending}
              className="px-4 py-2 text-sm text-white bg-blue-600 rounded-lg hover:bg-blue-700 disabled:opacity-50"
            >
              {renameFolderMut.isPending ? 'Saving…' : 'Save'}
            </button>
          </div>
        </div>
      )}

      {/* Move folder */}
      {moving && (
        <div className="bg-white dark:bg-gray-800 border border-blue-300 dark:border-blue-600 rounded-xl p-4">
          <p className="text-sm font-semibold text-gray-800 dark:text-gray-100 mb-2">Move folder</p>
          <select
            defaultValue={folder?.parent_id ?? ''}
            onChange={e => moveFolderMut.mutate(e.target.value ? Number(e.target.value) : null)}
            className="w-full border border-gray-200 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-gray-100 rounded-lg px-3 py-2 text-sm mb-3 focus:outline-none focus:border-blue-400"
          >
            <option value="">(none — top level)</option>
            {moveTargets.map(f => (
              <option key={f.id} value={f.id}>{f.name}</option>
            ))}
          </select>
          <div className="flex justify-end">
            <button
              onClick={() => setMoving(false)}
              className="px-4 py-2 text-sm text-gray-600 dark:text-gray-300 border border-gray-200 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-800 hover:bg-gray-50 dark:hover:bg-gray-700"
            >
              Close
            </button>
          </div>
        </div>
      )}

      {/* Delete folder confirmation */}
      {confirmDeleteFolder && (
        <div className="bg-red-50 dark:bg-red-900/20 border border-red-200 dark:border-red-800 rounded-xl p-4">
          <p className="text-sm font-semibold text-red-800 dark:text-red-300 mb-1">Delete this folder?</p>
          <p className="text-xs text-red-600 dark:text-red-400 mb-3">This will permanently delete the folder and all its quizzes and data sources.</p>
          <div className="flex gap-2">
            <button
              onClick={() => setConfirmDeleteFolder(false)}
              className="px-4 py-2 text-sm text-gray-600 dark:text-gray-300 border border-gray-200 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-800 hover:bg-gray-50 dark:hover:bg-gray-700"
            >
              Cancel
            </button>
            <button
              onClick={() => deleteFolderMut.mutate()}
              disabled={deleteFolderMut.isPending}
              className="px-4 py-2 text-sm text-white bg-red-600 rounded-lg hover:bg-red-700 disabled:opacity-50"
            >
              {deleteFolderMut.isPending ? 'Deleting…' : 'Delete folder'}
            </button>
          </div>
        </div>
      )}

      {/* ── In-progress (Resume) ── */}
      {active.length > 0 && (
        <section>
          <h2 className="text-xs font-semibold text-gray-400 uppercase tracking-wider mb-2">Resume</h2>
          <div className="space-y-2">
            {active.map(a => (
              <SwipeToDismiss key={a.id} onDismiss={() => abandonMut.mutate(a.id)}>
                <ResumeCard attempt={a} onResume={() => nav(`/attempts/${a.id}`)} />
              </SwipeToDismiss>
            ))}
          </div>
        </section>
      )}

      {/* ── Quick Quiz (ephemeral) ── */}
      <section>
        <h2 className="text-xs font-semibold text-gray-400 uppercase tracking-wider mb-2">Quick Quiz</h2>
        <button
          onClick={() => nav(`/folders/${fid}/quick-quiz`)}
          className="w-full flex items-center gap-3 p-4 bg-white dark:bg-gray-800 border-2 border-dashed border-gray-200 dark:border-gray-700 rounded-xl hover:border-blue-300 dark:hover:border-blue-600 hover:bg-blue-50 dark:hover:bg-blue-900/20 transition-all text-gray-500 dark:text-gray-400 hover:text-blue-600 dark:hover:text-blue-400"
        >
          <Zap size={18} />
          <span className="text-sm font-medium">Start a quick quiz…</span>
        </button>
      </section>

      {/* ── Saved Quizzes (collapsible) ── */}
      <section>
        <button
          onClick={() => setShowQuizzes(v => !v)}
          className="flex items-center gap-2 text-xs font-semibold text-gray-400 dark:text-gray-500 uppercase tracking-wider mb-2 hover:text-gray-600 dark:hover:text-gray-300 transition-colors w-full"
        >
          <BookMarked size={13} /> Saved Quizzes ({quizzes.length})
          {showQuizzes ? <ChevronUp size={13} className="ml-auto" /> : <ChevronDown size={13} className="ml-auto" />}
        </button>

        {showQuizzes && (
          <div className="space-y-2">
            <button
              onClick={() => nav(`/folders/${fid}/create-quiz`)}
              className="w-full text-left px-4 py-2.5 text-sm text-blue-600 dark:text-blue-400 bg-blue-50 dark:bg-blue-900/20 rounded-xl hover:bg-blue-100 dark:hover:bg-blue-900/30 transition-colors flex items-center gap-2"
            >
              <Plus size={14} /> New saved quiz
            </button>
            {quizzes.map(q => (
              <QuizCard
                key={q.id}
                quiz={q}
                confirmDelete={confirmDeleteQuiz === q.id}
                onPlay={() => playMut.mutate(q.id)}
                onRetake={() => retakeMut.mutate(q.id)}
                onDelete={() => setConfirmDeleteQuiz(confirmDeleteQuiz === q.id ? null : q.id)}
                onCancelDelete={() => setConfirmDeleteQuiz(null)}
                onConfirmDelete={() => deleteQuizMut.mutate(q.id)}
                pct={pct}
              />
            ))}
            {quizzes.length === 0 && (
              <p className="text-sm text-gray-400 dark:text-gray-600 py-4 text-center">No saved quizzes yet.</p>
            )}
          </div>
        )}
      </section>

      {/* ── Analytics (collapsible) ── */}
      <section>
        <button
          onClick={() => setShowAnalytics(v => !v)}
          className="flex items-center gap-2 text-xs font-semibold text-gray-400 dark:text-gray-500 uppercase tracking-wider mb-2 hover:text-gray-600 dark:hover:text-gray-300 transition-colors w-full"
        >
          <BarChart2 size={13} /> Analytics
          {showAnalytics ? <ChevronUp size={13} className="ml-auto" /> : <ChevronDown size={13} className="ml-auto" />}
        </button>

        {showAnalytics && analytics && (
          <div className="space-y-3">
            {analytics.score_over_time.length > 0 && (
              <div className="bg-white dark:bg-gray-800 rounded-xl border border-gray-200 dark:border-gray-700 p-4">
                <p className="text-sm font-semibold text-gray-700 dark:text-gray-200 mb-3">Score over time</p>
                <ResponsiveContainer width="100%" height={140}>
                  <LineChart data={analytics.score_over_time}>
                    <XAxis dataKey="date" tick={{ fontSize: 10 }} tickFormatter={d => new Date(d).toLocaleDateString()} />
                    <YAxis domain={[0, 100]} tick={{ fontSize: 10 }} unit="%" />
                    <Tooltip formatter={(v) => `${Number(v).toFixed(0)}%`} labelFormatter={d => new Date(d as string).toLocaleDateString()} />
                    <Line type="monotone" dataKey="pct" stroke="#3b82f6" strokeWidth={2} dot={{ r: 3 }} />
                  </LineChart>
                </ResponsiveContainer>
              </div>
            )}

            {analytics.weak_topics.length > 0 && (
              <div className="bg-white dark:bg-gray-800 rounded-xl border border-gray-200 dark:border-gray-700 p-4">
                <p className="text-sm font-semibold text-gray-700 dark:text-gray-200 mb-3">Weak topics</p>
                <div className="space-y-2">
                  {analytics.weak_topics.slice(0, 6).map(t => (
                    <div key={t.topic}>
                      <div className="flex justify-between text-xs mb-1">
                        <span className="text-gray-600 dark:text-gray-400">{t.topic}</span>
                        <span className="text-red-500 dark:text-red-400 font-medium">{t.wrong_pct.toFixed(0)}%</span>
                      </div>
                      <div className="h-1.5 bg-gray-100 dark:bg-gray-700 rounded-full">
                        <div className="h-1.5 bg-red-400 rounded-full" style={{ width: `${t.wrong_pct}%` }} />
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            )}

            {analytics.due_for_review.length > 0 && (
              <div className="bg-orange-50 dark:bg-orange-900/20 rounded-xl border border-orange-200 dark:border-orange-800 p-4">
                <div className="flex items-center justify-between mb-2">
                  <p className="text-sm font-semibold text-orange-800 dark:text-orange-300 flex items-center gap-1.5">
                    <Clock size={14} /> Due for review ({analytics.due_for_review.length})
                  </p>
                  <button
                    onClick={() => nav(`/folders/${fid}/quick-quiz?wrongOnly=true`)}
                    className="text-xs text-orange-600 dark:text-orange-400 font-medium hover:underline"
                  >
                    Review now →
                  </button>
                </div>
                <div className="space-y-1">
                  {analytics.due_for_review.slice(0, 4).map(q => (
                    <p key={q.id} className="text-xs text-orange-700 dark:text-orange-400 truncate">• {q.content}</p>
                  ))}
                  {analytics.due_for_review.length > 4 && (
                    <p className="text-xs text-orange-400 dark:text-orange-500">…and {analytics.due_for_review.length - 4} more</p>
                  )}
                </div>
              </div>
            )}

            {analytics.history.length > 0 && (
              <div className="bg-white dark:bg-gray-800 rounded-xl border border-gray-200 dark:border-gray-700 p-4">
                <p className="text-sm font-semibold text-gray-700 dark:text-gray-200 mb-3">History</p>
                <div className="space-y-2">
                  {analytics.history.slice().reverse().slice(0, 10).map(h => (
                    <div key={h.attempt_id} className="flex items-center justify-between text-sm">
                      <div className="min-w-0">
                        <p className="font-medium text-gray-700 dark:text-gray-200 truncate">{h.quiz_name}</p>
                        <p className="text-xs text-gray-400 dark:text-gray-500">{new Date(h.completed_at).toLocaleString()}</p>
                      </div>
                      <span className={`font-semibold flex-shrink-0 ml-2 ${pct(h.score, h.total) >= 70 ? 'text-green-600' : 'text-red-500'}`}>
                        {h.score}/{h.total}
                      </span>
                    </div>
                  ))}
                </div>
              </div>
            )}
          </div>
        )}
      </section>

      {/* ── Data Sources (collapsible) ── */}
      <section>
        <button
          onClick={() => setShowDataSources(v => !v)}
          className="flex items-center gap-2 text-xs font-semibold text-gray-400 dark:text-gray-500 uppercase tracking-wider mb-2 hover:text-gray-600 dark:hover:text-gray-300 transition-colors w-full"
        >
          <Database size={13} /> Data Sources ({sources.length})
          {showDataSources ? <ChevronUp size={13} className="ml-auto" /> : <ChevronDown size={13} className="ml-auto" />}
        </button>

        {showDataSources && (
          <div className="space-y-2">
            <button
              onClick={() => nav(`/folders/${fid}/datasources`)}
              className="w-full text-left px-4 py-2.5 text-sm text-blue-600 dark:text-blue-400 bg-blue-50 dark:bg-blue-900/20 rounded-xl hover:bg-blue-100 dark:hover:bg-blue-900/30 transition-colors"
            >
              + Import data source
            </button>
            {sources.map(s => (
              <div key={s.id} className="flex items-center gap-3 px-4 py-3 bg-white dark:bg-gray-800 rounded-xl border border-gray-200 dark:border-gray-700">
                <div className="flex-1 min-w-0">
                  <p className="text-sm font-medium text-gray-800 dark:text-gray-200">{s.name}</p>
                  <p className="text-xs text-gray-400 dark:text-gray-500">{s.question_count} questions</p>
                </div>
                <button onClick={() => deleteSourceMut.mutate(s.id)} className="p-1.5 text-gray-300 dark:text-gray-600 hover:text-red-500 transition-colors">
                  <Trash2 size={13} />
                </button>
              </div>
            ))}
          </div>
        )}
      </section>
    </div>
  )
}

function ResumeCard({ attempt, onResume }: { attempt: ActiveAttempt; onResume: () => void }) {
  const pct = attempt.total > 0 ? (attempt.answered / attempt.total) * 100 : 0
  return (
    <div className="bg-white dark:bg-gray-800 rounded-xl border border-blue-200 dark:border-blue-800 p-4">
      <div className="flex items-center justify-between mb-2">
        <div>
          <p className="font-semibold text-gray-800 dark:text-gray-100">{attempt.quiz_name || 'Quick Quiz'}</p>
          <p className="text-xs text-gray-400 dark:text-gray-500">{attempt.answered}/{attempt.total} answered · {attempt.mode}</p>
        </div>
        <button onClick={onResume} className="flex items-center gap-1.5 px-3 py-1.5 bg-blue-600 text-white text-sm rounded-lg hover:bg-blue-700">
          <Play size={13} /> Resume
        </button>
      </div>
      <div className="h-1.5 bg-gray-100 dark:bg-gray-700 rounded-full">
        <div className="h-1.5 bg-blue-400 rounded-full transition-all" style={{ width: `${pct}%` }} />
      </div>
    </div>
  )
}

function QuizCard({
  quiz, confirmDelete, onPlay, onRetake, onDelete, onCancelDelete, onConfirmDelete, pct,
}: {
  quiz: QuizWithStats
  confirmDelete: boolean
  onPlay: () => void
  onRetake: () => void
  onDelete: () => void
  onCancelDelete: () => void
  onConfirmDelete: () => void
  pct: (s: number, t: number) => number
}) {
  const hasScore = quiz.last_score !== null && quiz.last_total !== null
  const score = hasScore ? pct(quiz.last_score!, quiz.last_total!) : null

  return (
    <div className="bg-white dark:bg-gray-800 rounded-xl border border-gray-200 dark:border-gray-700 overflow-hidden">
      <div className="flex items-center gap-3 p-4">
        <div className="flex-1 min-w-0">
          <p className="font-semibold text-gray-800 dark:text-gray-100">{quiz.name}</p>
          <div className="flex items-center gap-2 mt-0.5">
            <span className={`text-xs px-1.5 py-0.5 rounded-full ${modeColor[quiz.mode] ?? 'bg-gray-100 text-gray-600 dark:bg-gray-700 dark:text-gray-400'}`}>
              {quiz.mode}
            </span>
            <span className="text-xs text-gray-400 dark:text-gray-500">{quiz.question_count} questions</span>
            {hasScore && (
              <span className={`text-xs font-semibold ${score! >= 70 ? 'text-green-600' : 'text-red-500'}`}>
                Last: {score}%
              </span>
            )}
          </div>
        </div>
        <div className="flex items-center gap-1.5">
          <button onClick={onPlay} title="Play" className="flex items-center gap-1 px-2.5 py-1.5 text-sm bg-blue-600 text-white rounded-lg hover:bg-blue-700">
            <Play size={13} /> Play
          </button>
          {hasScore && (
            <button onClick={onRetake} title="Retake (shuffled)" className="p-1.5 text-gray-400 dark:text-gray-500 hover:text-blue-600 dark:hover:text-blue-400 transition-colors">
              <RotateCcw size={15} />
            </button>
          )}
          <button onClick={onDelete} className="p-1.5 text-gray-300 dark:text-gray-600 hover:text-red-500 transition-colors">
            <Trash2 size={14} />
          </button>
        </div>
      </div>
      {confirmDelete && (
        <div className="flex items-center justify-between gap-3 px-4 py-2.5 bg-red-50 dark:bg-red-900/20 border-t border-red-100 dark:border-red-800">
          <p className="text-sm text-red-700 dark:text-red-400">Delete this quiz?</p>
          <div className="flex gap-2">
            <button onClick={onCancelDelete} className="px-3 py-1 text-xs text-gray-600 dark:text-gray-300 border border-gray-200 dark:border-gray-600 rounded-lg bg-white dark:bg-gray-700 hover:bg-gray-50 dark:hover:bg-gray-600">Cancel</button>
            <button onClick={onConfirmDelete} className="px-3 py-1 text-xs text-white bg-red-600 rounded-lg hover:bg-red-700">Delete</button>
          </div>
        </div>
      )}
    </div>
  )
}
