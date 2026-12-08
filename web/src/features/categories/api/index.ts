import { useQuery } from '@tanstack/react-query'
import { api } from '@/shared/api'

export type Category = { id: string; name: string; order: number }

export const useCategories = () =>
  useQuery({ queryKey: ['categories'], queryFn: () => api.get('categories').json<Category[]>() })
