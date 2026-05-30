import { Sun, Moon, Monitor } from 'lucide-react'
import { useTheme } from '../hooks/useTheme'
import type { Theme } from '../hooks/useTheme'

const options: { value: Theme; icon: typeof Sun; title: string }[] = [
  { value: 'light', icon: Sun, title: 'Light' },
  { value: 'system', icon: Monitor, title: 'System' },
  { value: 'dark', icon: Moon, title: 'Dark' },
]

export function ThemeToggle() {
  const { theme, setTheme } = useTheme()

  return (
    <div className="fixed bottom-4 right-4 z-50 flex items-center gap-0.5 bg-white dark:bg-gray-800 border border-gray-200 dark:border-gray-700 rounded-full p-1 shadow-lg">
      {options.map(({ value, icon: Icon, title }) => (
        <button
          key={value}
          onClick={() => setTheme(value)}
          title={title}
          className={`p-1.5 rounded-full transition-all ${
            theme === value
              ? 'bg-blue-600 text-white'
              : 'text-gray-400 dark:text-gray-500 hover:text-gray-700 dark:hover:text-gray-300'
          }`}
        >
          <Icon size={14} />
        </button>
      ))}
    </div>
  )
}
