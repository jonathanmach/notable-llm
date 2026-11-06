import { useParams, useNavigate, useSearchParams } from 'react-router-dom'
import { useMutation } from '@tanstack/react-query'
import { api } from '../api/client'
import { QuizBuilder } from '../components/QuizBuilder'
import type { QuizConfig } from '../components/QuizBuilder'

export function QuickQuiz() {
  const { id } = useParams<{ id: string }>()
  const fid = Number(id)
  const nav = useNavigate()
  const [searchParams] = useSearchParams()

  const mut = useMutation({
    mutationFn: (cfg: QuizConfig) => api.startEphemeral(fid, {
      mode: cfg.mode,
      count: cfg.count,
      datasources: cfg.datasources,
      datasource_folders: cfg.datasource_folders,
      topic: cfg.topic,
      wrong_only: cfg.wrong_only,
      flagged_only: cfg.flagged_only,
      filter_combinator: cfg.filter_combinator,
    }),
    onSuccess: (attempt) => nav(`/attempts/${attempt.id}`),
  })

  return (
    <QuizBuilder
      folderId={fid}
      title="Quick Quiz"
      submitLabel="Start"
      pendingLabel="Starting…"
      initialWrongOnly={searchParams.get('wrongOnly') === 'true'}
      onSubmit={mut.mutate}
      isPending={mut.isPending}
      randomize
    />
  )
}
