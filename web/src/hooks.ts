import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { isHTTPError } from 'ky'
import { useOutletContext } from 'react-router'
import { toast } from 'sonner'
import { api, type Category, type Package, type Settings, type User } from './api'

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

export const useSettings = () =>
  useQuery({ queryKey: ['settings'], queryFn: () => api.get('settings').json<Settings>() })

export const useCategories = () =>
  useQuery({ queryKey: ['categories'], queryFn: () => api.get('categories').json<Category[]>() })

export const usePackages = () =>
  useQuery({ queryKey: ['packages'], queryFn: () => api.get('packages').json<Package[]>() })

/** Mutação que recarrega os dados e avisa o resultado. Os erros são tratados no QueryClient. */
export function useAction<T>(action: (input: T) => Promise<unknown>, success: string) {
  const client = useQueryClient()
  return useMutation({
    mutationFn: action,
    onSuccess: () => toast.success(success),
    // também em caso de erro: um envio pela metade já criou a versão
    onSettled: () => client.invalidateQueries(),
  })
}
