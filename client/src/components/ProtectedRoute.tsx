import { Navigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'
import type { ReactNode } from 'react'

export default function ProtectedRoute({ children }: { children: ReactNode }) {
  const { user, isLoading } = useAuth()

  // Wait for the /me check before deciding whether to redirect.
  if (isLoading) return null

  if (!user) return <Navigate to="/login" replace />
  return <>{children}</>
}
