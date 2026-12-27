import type { FolderAnalytics, Topic } from '../api/client'

type WeakTopic = FolderAnalytics['weak_topics'][number]

export interface Accuracy {
  /** Raw accuracy, 0–100 */
  accuracy: number
  answered: number
  /** Accuracy shrunk towards your overall rate, so thin evidence barely moves it. Used for ranking. */
  score: number
}

export interface TopicStat extends Accuracy {
  id: number
  /** The topic's label, see topicLabel */
  topic: string
}

/** Fewest answers before a topic is suggested as weak. */
export const MIN_ANSWERS = 3

/** How many "virtual answers" at your overall accuracy each topic starts with. */
const PRIOR_WEIGHT = 4

/** "System Design › Caching", or just "Caching" for a topic that isn't under another. */
export const topicLabel = (name: string, parent?: string) => (parent ? `${parent} › ${name}` : name)

const sum = (rows: WeakTopic[], key: 'wrong' | 'total') => rows.reduce((a, t) => a + t[key], 0)

function overallRate(rows: WeakTopic[]): number {
  const total = sum(rows, 'total')
  return total ? (total - sum(rows, 'wrong')) / total : 0.5
}

/** Accuracy over all the answers in rows. */
function accuracyOf(rows: WeakTopic[], overall: number): Accuracy {
  const answered = sum(rows, 'total')
  const right = answered - sum(rows, 'wrong')
  return {
    accuracy: Math.round(answered ? (right / answered) * 100 : 0),
    answered,
    // Shrink each topic towards your overall accuracy: a single answer barely moves it,
    // while a topic you have missed many times sinks to the top.
    score: (right + PRIOR_WEIGHT * overall) / (answered + PRIOR_WEIGHT),
  }
}

export function topicStats(weak: WeakTopic[] | undefined): TopicStat[] {
  const rows = weak ?? []
  const overall = overallRate(rows)
  return rows
    .map(t => ({ id: t.topic_id, topic: topicLabel(t.topic, t.parent_topic), ...accuracyOf([t], overall) }))
    .sort((a, b) => a.score - b.score || b.answered - a.answered)
}

export const isWeak = (t: Accuracy, below: number) => t.answered >= MIN_ANSWERS && t.accuracy < below

/** A topic with the topics under it. ids, count and stat cover all of them. */
export interface TopicNode {
  id: number
  name: string
  label: string
  depth: number
  children: TopicNode[]
  /** Topics that have questions: this one, if it has any itself, and those under it */
  ids: number[]
  count: number
  stat?: Accuracy
}

/** Builds the tree of topics, weakest first at every level and never-answered ones last. */
export function buildTopicTree(topics: Topic[], weak: WeakTopic[] | undefined): TopicNode[] {
  const rows = weak ?? []
  const overall = overallRate(rows)
  const build = (parent: Topic | null, depth: number): TopicNode[] =>
    topics.filter(t => t.parent_id === (parent?.id ?? null)).map(t => {
      const children = build(t, depth + 1)
      const ids = [...(t.question_count ? [t.id] : []), ...children.flatMap(c => c.ids)]
      const answered = rows.filter(r => ids.includes(r.topic_id))
      return {
        id: t.id,
        name: t.name,
        label: topicLabel(t.name, parent?.name),
        depth,
        children,
        ids,
        count: t.question_count + children.reduce((a, c) => a + c.count, 0),
        stat: answered.length ? accuracyOf(answered, overall) : undefined,
      }
    }).sort((a, b) => {
      if (a.stat && b.stat) return a.stat.score - b.stat.score || b.stat.answered - a.stat.answered
      if (a.stat) return -1
      if (b.stat) return 1
      return a.name.localeCompare(b.name)
    })
  return build(null, 0)
}
