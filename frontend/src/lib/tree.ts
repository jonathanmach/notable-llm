import type { DataSource, DataSourceFolder, Folder } from '../api/client'

export interface SourceGroup {
  folder: DataSourceFolder
  children: SourceGroup[]
  leaves: DataSource[]
  depth: number
}

export interface SourceTree { groups: SourceGroup[]; leaves: DataSource[] }

export function buildSourceTree(folders: DataSourceFolder[], sources: DataSource[]): SourceTree {
  const foldersByParent = new Map<number | null, DataSourceFolder[]>()
  for (const f of folders) {
    const k = f.parent_id ?? null
    foldersByParent.set(k, [...(foldersByParent.get(k) ?? []), f])
  }
  const sourcesByFolder = new Map<number | null, DataSource[]>()
  for (const s of sources) {
    const k = s.data_source_folder_id ?? null
    sourcesByFolder.set(k, [...(sourcesByFolder.get(k) ?? []), s])
  }
  const build = (parent: number | null, depth: number): SourceGroup[] =>
    (foldersByParent.get(parent) ?? []).map(folder => ({
      folder,
      depth,
      leaves: sourcesByFolder.get(folder.id) ?? [],
      children: build(folder.id, depth + 1),
    }))
  return { groups: build(null, 0), leaves: sourcesByFolder.get(null) ?? [] }
}

export function groupLeafIds(g: SourceGroup): number[] {
  return [...g.leaves.map(l => l.id), ...g.children.flatMap(groupLeafIds)]
}

export function groupQuestionCount(g: SourceGroup): number {
  return g.leaves.reduce((a, l) => a + (l.question_count || 0), 0)
    + g.children.reduce((a, c) => a + groupQuestionCount(c), 0)
}

/** Ids of `id` and every descendant, for items with a parent_id (cycle-safe). */
export function descendantIds<T extends { id: number; parent_id: number | null }>(items: T[], id: number): Set<number> {
  const out = new Set<number>([id])
  let grew = true
  while (grew) {
    grew = false
    for (const it of items) {
      if (it.parent_id != null && out.has(it.parent_id) && !out.has(it.id)) {
        out.add(it.id)
        grew = true
      }
    }
  }
  return out
}

export function childFolders(folders: Folder[], parent: number | null): Folder[] {
  return folders.filter(f => (f.parent_id ?? null) === parent)
}
