interface Props {
  current: number
  total: number
  wrong: number
  correct: number
}

export function ProgressBar({ current, total, wrong, correct }: Props) {
  const pct = total > 0 ? (current / total) * 100 : 0
  return (
    <div className="flex items-center gap-3 px-4 py-3 bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700">
      <div className="flex-1 bg-gray-200 dark:bg-gray-700 rounded-full h-2">
        <div
          className="bg-blue-500 h-2 rounded-full transition-all duration-300"
          style={{ width: `${pct}%` }}
        />
      </div>
      <span className="text-sm text-gray-500 dark:text-gray-400 min-w-[50px] text-right">
        {current}/{total}
      </span>
      <span className="flex items-center gap-1 text-sm font-medium text-red-500 bg-red-50 dark:bg-red-900/30 px-2 py-0.5 rounded-full">
        ✕ {wrong}
      </span>
      <span className="flex items-center gap-1 text-sm font-medium text-green-600 dark:text-green-400 bg-green-50 dark:bg-green-900/30 px-2 py-0.5 rounded-full">
        ✓ {correct}
      </span>
    </div>
  )
}
