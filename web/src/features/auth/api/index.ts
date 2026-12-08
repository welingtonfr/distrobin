import { useQuery } from '@tanstack/react-query'
import { isHTTPError } from 'ky'
import { useOutletContext } from 'react-router'
import { api } from '@/shared/api'

export type Role = 'guest' | 'tester' | 'admin' | 'superadmin'
export type User = { id: string; name: string; email: string; role: Role }

export const canTest = (user: User) => user.role !== 'guest'
export const isAdmin = (user: User) => user.role === 'admin' || user.role === 'superadmin'

export const useMe = () =>
  useQuery({
    queryKey: ['me'],
    queryFn: async () => {
      try {
        return await api.get('auth/me').json<User>()
      } catch (error) {
        if (isHTTPError(error) && error.response.status === 401) return null
        throw error
      }
    },
  })

/** Usuário logado, disponível nas páginas dentro do Layout. */
export const useUser = () => useOutletContext<User>()
