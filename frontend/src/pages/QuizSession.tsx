import { useState, useEffect } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '../api/client'
import type { Question, Response, AttemptDetail } from '../api/client'
import { ProgressBar } from '../components/ProgressBar'
import { ChoiceCard } from '../components/ChoiceCard'
import { FormattedText } from '../components/FormattedText'
import { useSwipe } from '../hooks/useSwipe'
import { ChevronLeft, ChevronRight, Flag } from 'lucide-react'

export function QuizSession() {
  const { id } = useParams<{ id: string }>()
  const attemptId = Number(id)
  const nav = useNavigate()
  const qc = useQueryClient()

  const [currentIdx, setCurrentIdx] = useState(0)
  const [pendingChoice, setPendingChoice] = useState<number | null>(null)

  const { data, isLoading } = useQuery({
    queryKey: ['attempt', attemptId],
    queryFn: () => api.getAttempt(attemptId),
  })

  useEffect(() => {
    if (!data) return
    const responseMap = new Map(data.responses.map(r => [r.question_id, r]))
    const firstUnanswered = data.questions.findIndex(q => !responseMap.has(q.id))
    setCurrentIdx(firstUnanswered === -1 ? data.questions.length - 1 : firstUnanswered)
  }, [data?.attempt.id])

  const submitMut = useMutation({
    mutationFn: ({ choiceId, questionId }: { choiceId: number; questionId: number }) =>
      api.submitResponse(attemptId, { question_id: questionId, choice_id: choiceId }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['attempt', attemptId] })
      setPendingChoice(null)
    },
  })

  const toggleFlagMut = useMutation({
    mutationFn: async ({ questionId, flagged }: { questionId: number; flagged: boolean }) => {
      if (flagged) await api.unflagQuestion(attemptId, questionId)
      else await api.flagQuestion(attemptId, questionId)
    },
    onMutate: async ({ questionId, flagged }) => {
      await qc.cancelQueries({ queryKey: ['attempt', attemptId] })
      const prev = qc.getQueryData<AttemptDetail>(['attempt', attemptId])
      if (prev) {
        const nextFlagged = flagged
          ? prev.flagged.filter(f => f.question_id !== questionId)
          : [...prev.flagged, { id: -1, attempt_id: attemptId, question_id: questionId, note: '', created_at: new Date().toISOString() }]
        qc.setQueryData<AttemptDetail>(['attempt', attemptId], { ...prev, flagged: nextFlagged })
      }
      return { prev }
    },
    onError: (_e, _v, ctx) => {
      if (ctx?.prev) qc.setQueryData(['attempt', attemptId], ctx.prev)
    },
    onSettled: () => qc.invalidateQueries({ queryKey: ['attempt', attemptId] }),
  })

  const completeMut = useMutation({
    mutationFn: () => api.completeAttempt(attemptId),
    onSuccess: (result) => {
      qc.invalidateQueries({ queryKey: ['active-attempts'] })
      nav(`/attempts/${attemptId}/results`, { state: { attempt: result.attempt } })
    },
  })

  const questions = data?.questions ?? []
  const responses = data?.responses ?? []
  const responseMap = new Map<number, Response>(responses.map(r => [r.question_id, r]))

  const flaggedSet = new Set((data?.flagged ?? []).map(f => f.question_id))

  const currentQ: Question | undefined = questions[currentIdx]
  const currentResponse = responseMap.get(currentQ?.id)
  const isAnswered = !!currentResponse
  const isFlagged = currentQ ? flaggedSet.has(currentQ.id) : false

  const answeredCount = responses.length
  const wrong = responses.filter(r => !r.is_correct).length
  const correct = responses.filter(r => r.is_correct).length
  const isPractice = data?.attempt.mode === 'practice' || data?.attempt.mode === 'review'
  const isLastQuestion = currentIdx === questions.length - 1
  const allAnswered = answeredCount === questions.length

  const handleNext = () => {
    if (isLastQuestion) {
      if (allAnswered) completeMut.mutate()
    } else {
      setCurrentIdx(i => i + 1)
    }
  }

  const swipeHandlers = useSwipe({
    onLeft: () => {
      if (isAnswered) handleNext()
      else if (currentIdx < questions.length - 1) setCurrentIdx(i => i + 1)
    },
    onRight: () => {
      if (currentIdx > 0) setCurrentIdx(i => i - 1)
    },
  })

  if (isLoading || !data) return <div className="text-center py-16 text-gray-400 dark:text-gray-600">Loading…</div>

  const handleChoice = async (choiceId: number) => {
    if (isAnswered || submitMut.isPending) return
    setPendingChoice(choiceId)
    submitMut.mutate({ choiceId, questionId: currentQ!.id })
  }

  if (!currentQ) return null

  return (
    <div className="max-w-4xl mx-auto h-svh flex flex-col bg-white dark:bg-gray-900">
      <ProgressBar current={answeredCount} total={questions.length} wrong={wrong} correct={correct} />

      <div className="flex-1 overflow-y-auto p-4" {...swipeHandlers}>
        <div className="flex items-start justify-between gap-2 mb-5">
          <div className="text-gray-800 dark:text-gray-200 text-base leading-relaxed flex-1">
            <span className="font-semibold text-gray-400 dark:text-gray-500 mr-2">{currentIdx + 1}.</span>
            <FormattedText text={currentQ.content} inline />
          </div>
          <button
            onClick={() => toggleFlagMut.mutate({ questionId: currentQ.id, flagged: isFlagged })}
            aria-label={isFlagged ? 'Unflag question' : 'Flag question for review'}
            className={`p-2 rounded-lg flex-shrink-0 transition-colors ${
              isFlagged
                ? 'text-amber-500 hover:text-amber-600'
                : 'text-gray-300 dark:text-gray-600 hover:text-gray-500 dark:hover:text-gray-400'
            }`}
          >
            <Flag size={18} fill={isFlagged ? 'currentColor' : 'none'} />
          </button>
        </div>

        <div className="space-y-2.5">
          {currentQ.choices.map(choice => {
            const chosen = currentResponse?.choice_id === choice.id || pendingChoice === choice.id
            return (
              <ChoiceCard
                key={choice.id}
                choice={choice}
                selected={chosen}
                revealed={isPractice ? isAnswered : false}
                onClick={() => handleChoice(choice.id)}
                disabled={isAnswered || submitMut.isPending}
              />
            )
          })}
        </div>

        {isPractice && isAnswered && currentQ.explanation && (
          <div className={`mt-4 p-3 rounded-xl text-sm leading-relaxed border ${
            currentResponse.is_correct
              ? 'bg-green-50 dark:bg-green-900/20 text-green-800 dark:text-green-300 border-green-200 dark:border-green-800'
              : 'bg-red-50 dark:bg-red-900/20 text-red-800 dark:text-red-300 border-red-200 dark:border-red-800'
          }`}>
            <p className={`font-semibold mb-1 ${currentResponse.is_correct ? 'text-green-700 dark:text-green-400' : 'text-red-700 dark:text-red-400'}`}>
              {currentResponse.is_correct ? '✓ Right answer' : '✕ Not quite'}
            </p>
            <FormattedText text={currentQ.explanation} />
          </div>
        )}

        {!isPractice && isAnswered && (
          <p className="mt-3 text-xs text-center text-gray-400 dark:text-gray-600">Answer recorded</p>
        )}
      </div>

      <div className="p-4 border-t border-gray-100 dark:border-gray-800 flex items-center gap-2">
        <button
          onClick={() => setCurrentIdx(i => i - 1)}
          disabled={currentIdx === 0}
          className="p-2 rounded-lg border border-gray-200 dark:border-gray-700 text-gray-500 dark:text-gray-400 hover:bg-gray-50 dark:hover:bg-gray-800 disabled:opacity-30"
        >
          <ChevronLeft size={18} />
        </button>

        <div className="flex-1 flex items-center justify-center gap-1 overflow-hidden">
          {questions.map((q, i) => {
            const r = responseMap.get(q.id)
            const isCurrent = i === currentIdx
            return (
              <button
                key={q.id}
                onClick={() => setCurrentIdx(i)}
                className={`rounded-full flex-shrink-0 transition-all ${
                  isCurrent
                    ? 'w-3 h-3 bg-blue-500'
                    : r
                    ? r.is_correct
                      ? 'w-2 h-2 bg-green-400'
                      : 'w-2 h-2 bg-red-400'
                    : 'w-2 h-2 bg-gray-200 dark:bg-gray-700'
                }`}
              />
            )
          })}
        </div>

        {isAnswered ? (
          <button
            onClick={handleNext}
            disabled={completeMut.isPending}
            className="flex items-center gap-1 px-4 py-2 bg-blue-600 text-white rounded-lg text-sm font-medium hover:bg-blue-700 disabled:opacity-50"
          >
            {completeMut.isPending ? 'Saving…' : isLastQuestion ? allAnswered ? 'Finish' : 'Review' : 'Next'}
            {!isLastQuestion && <ChevronRight size={16} />}
          </button>
        ) : (
          <button
            onClick={() => setCurrentIdx(i => Math.min(i + 1, questions.length - 1))}
            disabled={currentIdx === questions.length - 1}
            className="p-2 rounded-lg border border-gray-200 dark:border-gray-700 text-gray-500 dark:text-gray-400 hover:bg-gray-50 dark:hover:bg-gray-800 disabled:opacity-30"
          >
            <ChevronRight size={18} />
          </button>
        )}
      </div>
    </div>
  )
}
