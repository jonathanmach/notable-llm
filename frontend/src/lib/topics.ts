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

export interface TopicNames {
  /** The broader topic, such as "System Design" */
  area?: string
  /** The topic itself, such as "Caching" */
  name: string
}

/**
 * How a topic is shown: the area and the topic always keep their own places.
 * Questions about an area itself, not a topic in it, are its "General" ones.
 */
export const topicNames = (name: string, parent: string | undefined, hasSubtopics: boolean): TopicNames =>
  hasSubtopics ? { area: name, name: 'General' } : { area: parent || undefined, name }

/** "System Design › Caching", or just "Git" for a topic that isn't in an area. */
export const topicLabel = ({ area, name }: TopicNames) => (area ? `${area} › ${name}` : name)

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
    .map(t => ({ id: t.topic_id, topic: topicLabel(topicNames(t.topic, t.parent_topic, t.has_subtopics)), ...accuracyOf([t], overall) }))
    .sort((a, b) => a.score - b.score || b.answered - a.answered)
}

export const isWeak = (t: Accuracy, below: number) => t.answered >= MIN_ANSWERS && t.accuracy < below

/** A row in the topic tree: an area with its topics, or one topic. */
export interface TopicNode {
  /** Of the topic. An area and its "General" row have the same one. */
  id: number
  name: string
  label: string
  depth: number
  children: TopicNode[]
  /** The topics to ask questions from when this is picked */
  ids: number[]
  count: number
  stat?: Accuracy
}

/** Builds the tree of topics, weakest first at both levels and never-answered ones last. */
export function buildTopicTree(topics: Topic[], weak: WeakTopic[] | undefined): TopicNode[] {
  const rows = weak ?? []
  const overall = overallRate(rows)
  const statOf = (ids: number[]) => {
    const answered = rows.filter(r => ids.includes(r.topic_id))
    return answered.length ? accuracyOf(answered, overall) : undefined
  }
  const weakestFirst = (a: TopicNode, b: TopicNode) => {
    if (a.stat && b.stat) return a.stat.score - b.stat.score || b.stat.answered - a.stat.answered
    if (a.stat) return -1
    if (b.stat) return 1
    return a.name.localeCompare(b.name)
  }
  const topicNode = (t: Topic, parent?: string): TopicNode => {
    const names = topicNames(t.name, parent, t.has_subtopics)
    return {
      id: t.id, name: names.name, label: topicLabel(names), depth: names.area ? 1 : 0,
      children: [], ids: [t.id], count: t.question_count, stat: statOf([t.id]),
    }
  }
  const areaNode = (t: Topic): TopicNode => {
    const children = topics.filter(c => c.parent_id === t.id).map(c => topicNode(c, t.name))
    if (t.question_count) children.push(topicNode(t))
    const ids = children.flatMap(c => c.ids)
    return {
      id: t.id, name: t.name, label: t.name, depth: 0,
      children: children.sort(weakestFirst), ids, count: children.reduce((n, c) => n + c.count, 0), stat: statOf(ids),
    }
  }
  return topics.filter(t => t.parent_id === null)
    .map(t => (t.has_subtopics ? areaNode(t) : topicNode(t)))
    .sort(weakestFirst)
}
