import { Navigate, Route, Routes, useLocation } from 'react-router-dom'
import type { ReactNode } from 'react'
import { ApiError } from './api/client'
import { useMe } from './api/hooks'
import { Layout } from './components/Layout'
import { AuthPage } from './pages/AuthPage'
import { ComparePage } from './pages/ComparePage'
import { DesignEditor } from './pages/DesignEditor'
import { ProjectList } from './pages/ProjectList'
import { ProjectOverview } from './pages/ProjectOverview'
import { XoverEditor } from './pages/XoverEditor'
import { Spinner } from './components/ui'

function RequireAuth({ children }: { children: ReactNode }) {
  const { data: me, isLoading, error } = useMe()
  const location = useLocation()
  if (isLoading) {
    return <div className="flex min-h-screen items-center justify-center"><Spinner /></div>
  }
  if (!me || (error instanceof ApiError && error.status === 401)) {
    return <Navigate to="/login" replace state={{ from: location }} />
  }
  return <Layout>{children}</Layout>
}

export function App() {
  return (
    <Routes>
      <Route path="/login" element={<AuthPage mode="login" />} />
      <Route path="/register" element={<AuthPage mode="register" />} />
      <Route path="/" element={<RequireAuth><ProjectList /></RequireAuth>} />
      <Route path="/projects/:projectId" element={<RequireAuth><ProjectOverview /></RequireAuth>} />
      <Route path="/projects/:projectId/designs/:designId" element={<RequireAuth><DesignEditor /></RequireAuth>} />
      <Route path="/projects/:projectId/compare" element={<RequireAuth><ComparePage /></RequireAuth>} />
      <Route path="/projects/:projectId/xover/:xoverId" element={<RequireAuth><XoverEditor /></RequireAuth>} />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}
