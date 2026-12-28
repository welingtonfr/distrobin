import { useQuery } from '@tanstack/react-query'
import { isHTTPError } from 'ky'
import { useOutletContext } from 'react-router'
import { api } from '@/shared/api'

export type Role = 'guest' | 'tester' | 'admin' | 'superadmin'
export type User = { id: string; name: string; email: string; role: Role }

export const canTest = (user: User) => user.role !== 'guest'
export const isSuperadmin = (user: User) => user.role === 'superadmin'
export const isAdmin = (user: User) => user.role === 'admin' || isSuperadmin(user)

export const meKey = ['me']

export const login = (data: FormData) => api.post('auth/login', { json: Object.fromEntries(data) })

export const logout = () => api.post('auth/logout')

export const useMe = () =>
  useQuery({
    queryKey: meKey,
    queryFn: async () => {
      try {
        return await api.get('auth/me').json<User>()
      } catch (error) {
        if (isHTTPError(error) && error.response.status === 401) return null
        throw error
      }
    },
  })

export const useUser = () => useOutletContext<User>()
