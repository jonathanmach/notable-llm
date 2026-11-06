const SERVER_URL_KEY = 'quiz_server_url'

export function getServerUrl(): string {
  return localStorage.getItem(SERVER_URL_KEY) ?? ''
}

export function setServerUrl(url: string): void {
  const trimmed = url.trim().replace(/\/+$/, '')
  if (trimmed) localStorage.setItem(SERVER_URL_KEY, trimmed)
  else localStorage.removeItem(SERVER_URL_KEY)
}

function base(): string {
  const server = getServerUrl()
  return server ? `${server}/api` : '/api'
}

async function req<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(base() + path, {
    method,
    headers: body !== undefined ? { 'Content-Type': 'application/json' } : undefined,
    body: body !== undefined ? JSON.stringify(body) : undefined,
  })
  if (!res.ok) throw new Error(await res.text())
  if (res.status === 204) return undefined as T
  return res.json()
}

export const api = {
  // Folders
  getFolders: () => req<Folder[]>('GET', '/folders'),
  createFolder: (b: Partial<Folder>) => req<Folder>('POST', '/folders', b),
  updateFolder: (id: number, b: Partial<Folder>) => req<Folder>('PUT', `/folders/${id}`, b),
  deleteFolder: (id: number) => req<void>('DELETE', `/folders/${id}`),
  getFolderAnalytics: (id: number) => req<FolderAnalytics>('GET', `/folders/${id}/analytics`),

  // Data sources (folder-scoped)
  getDataSources: (folderId: number) => req<DataSource[]>('GET', `/folders/${folderId}/datasources`),
  importDataSource: (folderId: number, b: ImportBody) =>
    req<DataSource>('POST', `/folders/${folderId}/datasources/import`, b),
  updateDataSource: (id: number, b: UpdateDataSourceBody) =>
    req<DataSource>('PATCH', `/datasources/${id}`, b),
  deleteDataSource: (id: number) => req<void>('DELETE', `/datasources/${id}`),

  // Data source folders (nested groups)
  getDataSourceFolders: (folderId: number) =>
    req<DataSourceFolder[]>('GET', `/folders/${folderId}/datasource-folders`),
  createDataSourceFolder: (folderId: number, b: CreateDataSourceFolderBody) =>
    req<DataSourceFolder>('POST', `/folders/${folderId}/datasource-folders`, b),
  updateDataSourceFolder: (id: number, b: UpdateDataSourceFolderBody) =>
    req<DataSourceFolder>('PATCH', `/datasource-folders/${id}`, b),
  deleteDataSourceFolder: (id: number, cascade = false) =>
    req<void>('DELETE', `/datasource-folders/${id}${cascade ? '?cascade=true' : ''}`),

  // Questions
  getQuestions: (p: QuestionParams) => {
    const qs = new URLSearchParams()
    if (p.datasources && p.datasources.length) qs.set('datasource', p.datasources.join(','))
    if (p.datasourceFolders && p.datasourceFolders.length) qs.set('datasource_folder', p.datasourceFolders.join(','))
    for (const t of p.topics ?? []) qs.append('topic', t)
    if (p.wrongOnly) qs.set('wrong_only', 'true')
    if (p.flaggedOnly) qs.set('flagged_only', 'true')
    if (p.filterCombinator) qs.set('filter_combinator', p.filterCombinator)
    if (p.folder) qs.set('folder', String(p.folder))
    if (p.limit) qs.set('limit', String(p.limit))
    return req<Question[]>('GET', `/questions?${qs}`)
  },
  getTopics: (datasources?: number[], datasourceFolders?: number[]) => {
    const qs = new URLSearchParams()
    if (datasources && datasources.length) qs.set('datasource', datasources.join(','))
    if (datasourceFolders && datasourceFolders.length) qs.set('datasource_folder', datasourceFolders.join(','))
    const s = qs.toString()
    return req<string[]>('GET', `/topics${s ? `?${s}` : ''}`)
  },

  // Saved quizzes
  getQuizzes: (folderId: number) => req<QuizWithStats[]>('GET', `/folders/${folderId}/quizzes`),
  createQuiz: (folderId: number, b: CreateQuizBody) =>
    req<Quiz>('POST', `/folders/${folderId}/quizzes`, b),
  deleteQuiz: (id: number) => req<void>('DELETE', `/quizzes/${id}`),
  getQuizWithQuestions: (id: number) => req<QuizDetail>('GET', `/quizzes/${id}`),

  // Play / retake
  playQuiz: (quizId: number, mode?: string) =>
    req<Attempt>('POST', `/quizzes/${quizId}/play`, { mode }),
  retakeQuiz: (quizId: number, mode?: string) =>
    req<Attempt>('POST', `/quizzes/${quizId}/retake`, { mode }),

  // Ephemeral attempt
  startEphemeral: (folderId: number, b: EphemeralBody) =>
    req<Attempt>('POST', `/folders/${folderId}/attempts`, b),

  // Resume
  getActiveAttempts: (folderId: number) =>
    req<ActiveAttempt[]>('GET', `/folders/${folderId}/attempts/active`),
  getAttempt: (id: number) => req<AttemptDetail>('GET', `/attempts/${id}`),
  deleteAttempt: (id: number) => req<void>('DELETE', `/attempts/${id}`),

  // Attempt actions
  submitResponse: (attemptId: number, b: ResponseBody) =>
    req<ResponseResult>('POST', `/attempts/${attemptId}/responses`, b),
  completeAttempt: (attemptId: number) =>
    req<AttemptDetail>('PATCH', `/attempts/${attemptId}/complete`, {}),

  // Flagged questions
  flagQuestion: (attemptId: number, questionId: number) =>
    req<FlaggedQuestion>('POST', `/attempts/${attemptId}/flagged-questions`, { question_id: questionId }),
  unflagQuestion: (attemptId: number, questionId: number) =>
    req<void>('DELETE', `/attempts/${attemptId}/flagged-questions/${questionId}`),
}

// ── Types ─────────────────────────────────────────────────────────────────────

export interface DataSource {
  id: number; folder_id: number; data_source_folder_id: number | null
  name: string; description: string
  file_path: string; format: string; imported_at: string; question_count: number
}

export interface DataSourceFolder {
  id: number; folder_id: number; parent_id: number | null
  name: string; description: string; created_at: string
}

export interface ImportBody {
  name: string; description: string; file_path: string
  parent_id?: number | null
}

export interface UpdateDataSourceBody {
  name?: string; description?: string
  data_source_folder_id?: number | null
  clear_folder?: boolean
}

export interface CreateDataSourceFolderBody {
  name: string; description?: string; parent_id?: number | null
}

export interface UpdateDataSourceFolderBody {
  name?: string; description?: string
  parent_id?: number | null
  clear_parent?: boolean
}

export interface Choice {
  id: number; question_id: number; label: string; content: string; is_correct: boolean
}

export interface Question {
  id: number; data_source_id: number; content: string
  explanation: string; topic: string; type: string; choices: Choice[]
}

export interface QuestionParams {
  datasources?: number[]; datasourceFolders?: number[]
  topics?: string[]; wrongOnly?: boolean; flaggedOnly?: boolean; filterCombinator?: 'and' | 'or'; folder?: number; limit?: number
}

export interface FlaggedQuestion {
  id: number; attempt_id: number; question_id: number; note: string; created_at: string
}

export interface Folder {
  id: number; parent_id: number | null; name: string; description: string; color: string; created_at: string
}

export interface Quiz {
  id: number; folder_id: number; name: string; mode: string; created_at: string
}

export interface QuizWithStats extends Quiz {
  question_count: number; last_score: number | null; last_total: number | null
}

export interface QuizDetail { quiz: Quiz; questions: Question[] }

export interface CreateQuizBody { name: string; mode: string; question_ids: number[] }

export interface EphemeralBody {
  mode: string
  question_ids?: number[]
  count?: number
  datasources?: number[]
  datasource_folders?: number[]
  topics?: string[]
  wrong_only?: boolean
  flagged_only?: boolean
  filter_combinator?: 'and' | 'or'
}

export interface Attempt {
  id: number; folder_id: number; quiz_id: number | null; mode: string
  started_at: string; completed_at: string | null; score: number; total: number
}

export interface ActiveAttempt extends Attempt {
  answered: number; quiz_name: string
}

export interface AttemptDetail {
  attempt: Attempt; questions: Question[]; responses: Response[]; flagged: FlaggedQuestion[]
}

export interface Response {
  id: number; attempt_id: number; question_id: number
  choice_id: number; is_correct: boolean; answered_at: string
}

export interface ResponseBody { question_id: number; choice_id: number }

export interface ResponseResult { response: Response; question: Question }

export interface FolderAnalytics {
  score_over_time: Array<{ date: string; score: number; total: number; pct: number }>
  weak_topics: Array<{ topic: string; wrong: number; total: number; wrong_pct: number }>
  history: Array<{ attempt_id: number; quiz_name: string; mode: string; score: number; total: number; completed_at: string }>
  due_for_review: Array<{ id: number; content: string; topic: string }>
}
