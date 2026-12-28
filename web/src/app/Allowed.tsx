import type { ReactNode } from 'react'
import { Navigate } from 'react-router'
import { useUser, type User } from '@/features/auth/api'

export function Allowed({ allowed, children }: { allowed: (user: User) => boolean; children: ReactNode }) {
  return allowed(useUser()) ? children : <Navigate to="/" replace />
}
