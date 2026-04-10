import { Navigate, Route, Routes } from 'react-router-dom'
import { Box } from '@mui/material'
import { AppNavbar } from './components/AppNavbar'
import { ProtectedRoute } from './components/ProtectedRoute'
import { LoginPage } from './pages/LoginPage'
import { RegisterPage } from './pages/RegisterPage'
import { ProjectsPage } from './pages/ProjectsPage'
import { ProjectDetailPage } from './pages/ProjectDetailPage'
import { useAuth } from './auth/AuthContext'

function Layout({ children }: { children: React.ReactNode }) {
  return (
    <Box sx={{ minHeight: '100vh', bgcolor: 'background.default' }}>
      <AppNavbar />
      {children}
    </Box>
  )
}

export default function App() {
  const { token } = useAuth()

  return (
    <Layout>
      <Routes>
        <Route path="/" element={<Navigate to={token ? '/projects' : '/login'} replace />} />
        <Route
          path="/login"
          element={token ? <Navigate to="/projects" replace /> : <LoginPage />}
        />
        <Route
          path="/register"
          element={token ? <Navigate to="/projects" replace /> : <RegisterPage />}
        />
        <Route
          path="/projects"
          element={
            <ProtectedRoute>
              <ProjectsPage />
            </ProtectedRoute>
          }
        />
        <Route
          path="/projects/:id"
          element={
            <ProtectedRoute>
              <ProjectDetailPage />
            </ProtectedRoute>
          }
        />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </Layout>
  )
}
