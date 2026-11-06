export const pct = (score: number, total: number) => (total > 0 ? Math.round((score / total) * 100) : 0)

export const plural = (n: number, one: string, many = one + 's') => `${n} ${n === 1 ? one : many}`

export function fmtDay(iso: string): string {
  return new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'long' })
}

export function fmtShortDay(iso: string): string {
  return new Date(iso).toLocaleDateString(undefined, { day: 'numeric', month: 'short' })
}

export function fmtTime(iso: string): string {
  return new Date(iso).toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' })
}

export function modeLabel(mode: string): string {
  return mode === 'exam' ? 'Exam' : mode === 'review' ? 'Review' : 'Practice'
}

export const initial = (name: string) => (name.trim()[0] ?? '?').toUpperCase()
