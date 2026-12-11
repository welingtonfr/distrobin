import { keepPreviousData, useQuery } from '@tanstack/react-query'
import type { Role, User } from '@/features/auth/api'
import { api } from '@/shared/api'

export type UserPage = { items: User[]; total: number; page: number; pageSize: number }

const roles: Role[] = ['guest', 'tester', 'admin', 'superadmin']

export const assignableRoles = (actor: User) =>
  roles.filter((role) => role !== 'superadmin' || actor.role === 'superadmin')

export const canChangeRole = (actor: User, target: User) =>
  actor.id !== target.id && assignableRoles(actor).includes(target.role)

export const canDelete = (actor: User, target: User) => actor.role === 'superadmin' && actor.id !== target.id

export const useUsers = (page: number) =>
  useQuery({
    queryKey: ['users', page],
    queryFn: () => api.get('users', { searchParams: { page } }).json<UserPage>(),
    placeholderData: keepPreviousData,
  })

export const setRole = (userId: string, role: string) => api.patch(`users/${userId}/role`, { json: { role } })

export const deleteUser = (userId: string) => api.delete(`users/${userId}`)

export const changePassword = (current: string, next: string) =>
  api.put('auth/password', { json: { current, new: next } })
