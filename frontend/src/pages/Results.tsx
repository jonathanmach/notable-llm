import { useLocation, useNavigate, useParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { api } from '../api/client'
import type { Attempt } from '../api/client'
import { CheckCircle, XCircle, RotateCcw, Home } from 'lucide-react'

export function Results() {
  const { id } = useParams<{ id: string }>()
  const attemptId = Number(id)
  const nav = useNavigate()
  const location = useLocation()
  const attempt = (location.state as { attempt: Attempt } | null)?.attempt

  const { data: detail } = useQuery({
    queryKey: ['attempt', attemptId],
    queryFn: () => api.getAttempt(attemptId),
    enabled: !!attemptId,
  })

  if (!attempt) { nav('/'); return null }

  const pct = attempt.total > 0 ? Math.round((attempt.score / attempt.total) * 100) : 0
  const passed = pct >= 70
  const folderId = detail?.attempt.folder_id ?? attempt.folder_id
  const quizId = detail?.attempt.quiz_id

  return (
    <div className="max-w-md mx-auto p-4 pt-8">
      <div className="text-center mb-8">
        <div className={`w-24 h-24 rounded-full flex items-center justify-center mx-auto mb-4 ${passed ? 'bg-green-100 dark:bg-green-900/30' : 'bg-red-100 dark:bg-red-900/30'}`}>
          <span className={`text-3xl font-bold ${passed ? 'text-green-600 dark:text-green-400' : 'text-red-600 dark:text-red-400'}`}>{pct}%</span>
        </div>
        <h1 className="text-2xl font-bold text-gray-900 dark:text-gray-50 mb-1">{passed ? 'Great job!' : 'Keep practicing'}</h1>
        <p className="text-gray-500 dark:text-gray-400">{attempt.score} correct out of {attempt.total}</p>
      </div>

      <div className="grid grid-cols-2 gap-3 mb-6">
        <div className="bg-green-50 dark:bg-green-900/20 rounded-xl p-4 text-center">
          <CheckCircle size={20} className="text-green-500 mx-auto mb-1" />
          <p className="text-2xl font-bold text-green-700 dark:text-green-400">{attempt.score}</p>
          <p className="text-xs text-green-600 dark:text-green-500">Correct</p>
        </div>
        <div className="bg-red-50 dark:bg-red-900/20 rounded-xl p-4 text-center">
          <XCircle size={20} className="text-red-500 mx-auto mb-1" />
          <p className="text-2xl font-bold text-red-700 dark:text-red-400">{attempt.total - attempt.score}</p>
          <p className="text-xs text-red-600 dark:text-red-500">Incorrect</p>
        </div>
      </div>

      <div className="space-y-2">
        {quizId && (
          <button
            onClick={() => api.retakeQuiz(quizId).then(a => nav(`/attempts/${a.id}`))}
            className="w-full flex items-center justify-center gap-2 py-3 bg-blue-600 text-white rounded-xl font-semibold hover:bg-blue-700"
          >
            <RotateCcw size={16} /> Retake (shuffled)
          </button>
        )}
        <button
          onClick={() => nav(`/folders/${folderId}`)}
          className="w-full flex items-center justify-center gap-2 py-3 border border-gray-200 dark:border-gray-700 text-gray-700 dark:text-gray-300 rounded-xl font-semibold hover:bg-gray-50 dark:hover:bg-gray-800"
        >
          <Home size={16} /> Back to Folder
        </button>
      </div>
    </div>
  )
}
