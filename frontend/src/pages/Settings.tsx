import { useNavigate } from 'react-router-dom'
import { ArrowLeft, Sun, Moon, Monitor } from 'lucide-react'
import { useTheme } from '../hooks/useTheme'
import type { Theme } from '../hooks/useTheme'

const THEME_OPTIONS: { value: Theme; icon: typeof Sun; label: string; desc: string }[] = [
  { value: 'light', icon: Sun, label: 'Light', desc: 'Always light' },
  { value: 'system', icon: Monitor, label: 'System', desc: 'Match device' },
  { value: 'dark', icon: Moon, label: 'Dark', desc: 'Always dark' },
]

export function Settings() {
  const nav = useNavigate()
  const { theme, setTheme } = useTheme()

  return (
    <div className="max-w-2xl mx-auto p-4">
      <div className="flex items-center gap-3 mb-6">
        <button onClick={() => nav('/')} className="p-2 text-gray-500 dark:text-gray-400 hover:text-gray-800 dark:hover:text-gray-200">
          <ArrowLeft size={18} />
        </button>
        <h1 className="text-xl font-bold text-gray-900 dark:text-gray-50">Settings</h1>
      </div>

      <div>
        <label className="block text-xs font-semibold text-gray-400 dark:text-gray-500 uppercase tracking-wider mb-2">Appearance</label>
        <div className="grid grid-cols-3 gap-2">
          {THEME_OPTIONS.map(({ value, icon: Icon, label, desc }) => (
            <button
              key={value}
              onClick={() => setTheme(value)}
              className={`p-3 rounded-xl border-2 text-left transition-all ${
                theme === value
                  ? 'border-blue-500 bg-blue-50 dark:bg-blue-900/20'
                  : 'border-gray-200 dark:border-gray-700 hover:border-gray-300 dark:hover:border-gray-600'
              }`}
            >
              <Icon size={16} className={`mb-1 ${theme === value ? 'text-blue-600 dark:text-blue-400' : 'text-gray-500 dark:text-gray-400'}`} />
              <p className={`text-sm font-semibold ${theme === value ? 'text-blue-700 dark:text-blue-400' : 'text-gray-800 dark:text-gray-200'}`}>{label}</p>
              <p className="text-xs text-gray-500 dark:text-gray-400 mt-0.5">{desc}</p>
            </button>
          ))}
        </div>
      </div>
    </div>
  )
}
