import type { EphemeralBody } from '../api/client'

// The last quick-quiz setup per notebook, so "Same as last time" can relaunch it.
export interface LastQuiz { body: EphemeralBody; summary: string }

const key = (fid: number) => `quiz_last_setup_${fid}`

export function loadLastQuiz(fid: number): LastQuiz | null {
  try {
    const raw = localStorage.getItem(key(fid))
    const last = raw ? (JSON.parse(raw) as LastQuiz) : null
    // Setups saved when topics were plain names can't be started any more.
    return last?.body.topics?.some(t => typeof t !== 'number') ? null : last
  } catch {
    return null
  }
}

export function saveLastQuiz(fid: number, q: LastQuiz) {
  try { localStorage.setItem(key(fid), JSON.stringify(q)) } catch { /* storage unavailable */ }
}
