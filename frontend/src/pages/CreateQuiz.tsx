import { useParams, useNavigate } from 'react-router-dom'
import { useMutation } from '@tanstack/react-query'
import { api } from '../api/client'
import { QuizBuilder } from '../components/QuizBuilder'
import type { QuizConfig } from '../components/QuizBuilder'

export function CreateQuiz() {
  const { id } = useParams<{ id: string }>()
  const fid = Number(id)
  const nav = useNavigate()

  const mut = useMutation({
    mutationFn: (cfg: QuizConfig) => api.createQuiz(fid, { name: cfg.name ?? '', mode: cfg.mode, question_ids: cfg.question_ids }),
    onSuccess: () => nav(`/folders/${fid}`),
  })

  return (
    <QuizBuilder
      folderId={fid}
      title="New Quiz"
      showName
      submitLabel="Create Quiz"
      pendingLabel="Creating…"
      onSubmit={mut.mutate}
      isPending={mut.isPending}
    />
  )
}
