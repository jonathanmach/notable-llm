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
    for (const t of p.topics ?? []) qs.append('topic', String(t))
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
    return req<Topic[]>('GET', `/topics${s ? `?${s}` : ''}`)
  },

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
}

export interface CreateDataSourceFolderBody {
  name: string; description?: string; parent_id?: number | null
}

export interface UpdateDataSourceFolderBody {
  name?: string; description?: string
  parent_id?: number | null
}

export interface Choice {
  id: number; question_id: number; label: string; content: string; is_correct: boolean
}

export interface Topic {
  id: number; parent_id: number | null; name: string; has_subtopics: boolean
  /** Its own questions, not those of the topics under it */
  question_count: number
}

export interface QuestionTopic {
  id: number; parent_id: number | null; name: string; has_subtopics: boolean; parent?: QuestionTopic
}

export interface Question {
  id: number; data_source_id: number; content: string
  explanation: string; topic: QuestionTopic | null; type: string; choices: Choice[]
}

export interface QuestionParams {
  datasources?: number[]; datasourceFolders?: number[]
  topics?: number[]; wrongOnly?: boolean; flaggedOnly?: boolean; filterCombinator?: 'and' | 'or'; folder?: number; limit?: number
}

export interface FlaggedQuestion {
  id: number; attempt_id: number; question_id: number; note: string; created_at: string
}

export interface Folder {
  id: number; parent_id: number | null; name: string; description: string; color: string; created_at: string
}

export interface EphemeralBody {
  mode: string
  question_ids?: number[]
  count?: number
  datasources?: number[]
  datasource_folders?: number[]
  topics?: number[]
  wrong_only?: boolean
  flagged_only?: boolean
  filter_combinator?: 'and' | 'or'
}

export interface Attempt {
  id: number; folder_id: number; mode: string
  started_at: string; completed_at: string | null; score: number; total: number
}

export interface ActiveAttempt extends Attempt {
  answered: number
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
  weak_topics: Array<{
    topic_id: number; topic: string; parent_topic: string; has_subtopics: boolean
    wrong: number; total: number; wrong_pct: number
  }>
  history: Array<{ attempt_id: number; mode: string; score: number; total: number; completed_at: string }>
  due_for_review: Array<{ id: number; content: string; topic: string }>
}
