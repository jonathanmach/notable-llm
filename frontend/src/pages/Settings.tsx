import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { ArrowLeft, Sun, Moon, Monitor, Server, Check } from 'lucide-react'
import { useTheme } from '../hooks/useTheme'
import type { Theme } from '../hooks/useTheme'
import { getServerUrl, setServerUrl } from '../api/client'

const THEME_OPTIONS: { value: Theme; icon: typeof Sun; label: string; desc: string }[] = [
  { value: 'light', icon: Sun, label: 'Light', desc: 'Always light' },
  { value: 'system', icon: Monitor, label: 'System', desc: 'Match device' },
  { value: 'dark', icon: Moon, label: 'Dark', desc: 'Always dark' },
]

export function Settings() {
  const nav = useNavigate()
  const { theme, setTheme } = useTheme()
  const [serverUrl, setServerUrlState] = useState(getServerUrl)
  const [saved, setSaved] = useState(false)

  function handleSaveServerUrl() {
    setServerUrl(serverUrl)
    setSaved(true)
    setTimeout(() => setSaved(false), 2000)
  }

  return (
    <div className="max-w-2xl mx-auto p-4">
      <div className="flex items-center gap-3 mb-6">
        <button onClick={() => nav('/')} className="p-2 text-gray-500 dark:text-gray-400 hover:text-gray-800 dark:hover:text-gray-200">
          <ArrowLeft size={18} />
        </button>
        <h1 className="text-xl font-bold text-gray-900 dark:text-gray-50">Settings</h1>
      </div>

      <div className="mb-6">
        <label className="block text-xs font-semibold text-gray-400 dark:text-gray-500 uppercase tracking-wider mb-2">
          Backend Server
        </label>
        <div className="flex gap-2 items-start">
          <div className="flex-1 relative">
            <Server size={14} className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400" />
            <input
              type="url"
              value={serverUrl}
              onChange={e => { setServerUrlState(e.target.value); setSaved(false) }}
              onKeyDown={e => e.key === 'Enter' && handleSaveServerUrl()}
              placeholder="http://192.168.x.x:8090"
              className="w-full pl-8 pr-3 py-2.5 text-sm rounded-xl border border-gray-200 dark:border-gray-700 bg-white dark:bg-gray-800 text-gray-900 dark:text-gray-100 placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-blue-500"
            />
          </div>
          <button
            onClick={handleSaveServerUrl}
            className={`px-4 py-2.5 rounded-xl text-sm font-semibold transition-all flex items-center gap-1.5 ${
              saved
                ? 'bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400'
                : 'bg-blue-600 text-white hover:bg-blue-700'
            }`}
          >
            {saved ? <><Check size={14} /> Saved</> : 'Save'}
          </button>
        </div>
        <p className="text-xs text-gray-400 dark:text-gray-500 mt-1.5">
          Required for Android. Leave empty to use the default proxy (web only).
        </p>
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
