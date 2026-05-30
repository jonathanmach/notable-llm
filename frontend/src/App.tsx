import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { BrowserRouter, Routes, Route } from 'react-router-dom'
import { Home } from './pages/Home'
import { DataSources } from './pages/DataSources'
import { FolderDetail } from './pages/FolderDetail'
import { CreateQuiz } from './pages/CreateQuiz'
import { QuickQuiz } from './pages/QuickQuiz'
import { QuizSession } from './pages/QuizSession'
import { Results } from './pages/Results'
import { Settings } from './pages/Settings'
import { useTheme } from './hooks/useTheme'

const qc = new QueryClient()

function AppInner() {
  useTheme() // keep theme in sync
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Home />} />
        <Route path="/settings" element={<Settings />} />
        <Route path="/folders/:id" element={<FolderDetail />} />
        <Route path="/folders/:id/datasources" element={<DataSources />} />
        <Route path="/folders/:id/create-quiz" element={<CreateQuiz />} />
        <Route path="/folders/:id/quick-quiz" element={<QuickQuiz />} />
        <Route path="/attempts/:id" element={<QuizSession />} />
        <Route path="/attempts/:id/results" element={<Results />} />
      </Routes>
    </BrowserRouter>
  )
}

export default function App() {
  return (
    <QueryClientProvider client={qc}>
      <AppInner />
    </QueryClientProvider>
  )
}
