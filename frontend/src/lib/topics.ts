import type { FolderAnalytics } from '../api/client'

export interface TopicStat {
  topic: string
  /** Raw accuracy, 0–100 */
  accuracy: number
  answered: number
  /** Accuracy shrunk towards your overall rate, so thin evidence barely moves it. Used for ranking. */
  score: number
}

/** Fewest answers before a topic is suggested as weak. */
export const MIN_ANSWERS = 3

/** How many "virtual answers" at your overall accuracy each topic starts with. */
const PRIOR_WEIGHT = 4

export function topicStats(weak: FolderAnalytics['weak_topics'] | undefined): TopicStat[] {
  const rows = weak ?? []
  const totalAnswers = rows.reduce((a, t) => a + t.total, 0)
  const totalRight = rows.reduce((a, t) => a + t.total - t.wrong, 0)
  // Shrink each topic towards your overall accuracy: a single answer barely moves it,
  // while a topic you have missed many times sinks to the top.
  const overall = totalAnswers ? totalRight / totalAnswers : 0.5
  return rows
    .map(t => {
      const right = t.total - t.wrong
      return {
        topic: t.topic,
        accuracy: Math.round(t.total ? (right / t.total) * 100 : 0),
        answered: t.total,
        score: (right + PRIOR_WEIGHT * overall) / (t.total + PRIOR_WEIGHT),
      }
    })
    .sort((a, b) => a.score - b.score || b.answered - a.answered)
}

export const isWeak = (t: TopicStat, below: number) => t.answered >= MIN_ANSWERS && t.accuracy < below
