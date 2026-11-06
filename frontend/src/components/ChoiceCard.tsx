import type { KeyboardEvent } from 'react'
import type { Choice } from '../api/client'
import { FormattedText } from './FormattedText'

interface Props {
  choice: Choice
  selected?: boolean
  revealed?: boolean
  onClick?: () => void
  disabled?: boolean
}

export function ChoiceCard({ choice, selected, revealed, onClick, disabled }: Props) {
  let bg = 'bg-white dark:bg-gray-800 border-gray-200 dark:border-gray-700 hover:border-blue-300 hover:bg-blue-50 dark:hover:bg-blue-900/20'
  let label = 'bg-gray-100 dark:bg-gray-700 text-gray-600 dark:text-gray-300'

  if (revealed) {
    if (choice.is_correct) {
      bg = 'bg-green-50 dark:bg-green-900/20 border-green-400 dark:border-green-600'
      label = 'bg-green-500 text-white'
    } else if (selected && !choice.is_correct) {
      bg = 'bg-red-50 dark:bg-red-900/20 border-red-400 dark:border-red-600'
      label = 'bg-red-500 text-white'
    } else {
      bg = 'bg-white dark:bg-gray-800 border-gray-200 dark:border-gray-700'
    }
  } else if (selected) {
    bg = 'bg-blue-50 dark:bg-blue-900/20 border-blue-400'
    label = 'bg-blue-500 text-white'
  }

  const inactive = disabled || revealed

  const handleKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    if (inactive || !onClick) return
    if (event.key === 'Enter' || event.key === ' ') {
      event.preventDefault()
      onClick()
    }
  }

  return (
    <div
      role="button"
      tabIndex={inactive ? -1 : 0}
      onClick={inactive ? undefined : onClick}
      onKeyDown={handleKeyDown}
      aria-disabled={inactive}
      className={`w-full text-left flex items-start gap-3 p-4 rounded-xl border-2 transition-all focus:outline-none focus:ring-2 focus:ring-blue-400 focus:ring-offset-2 focus:ring-offset-white dark:focus:ring-offset-gray-900 ${bg} ${
        inactive ? 'cursor-default' : 'cursor-pointer'
      }`}
    >
      <span className={`flex-shrink-0 w-7 h-7 rounded-full flex items-center justify-center text-sm font-semibold ${label}`}>
        {choice.label}
      </span>
      <FormattedText text={choice.content} className="text-gray-800 dark:text-gray-200 leading-snug pt-0.5" />
    </div>
  )
}
