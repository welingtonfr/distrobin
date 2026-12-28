import { useQuery } from '@tanstack/react-query'
import { api } from '@/shared/api'

export type Category = { id: string; name: string; order: number }

export const useCategories = () =>
  useQuery({ queryKey: ['categories'], queryFn: () => api.get('categories').json<Category[]>() })

export const saveCategory = ({ id, ...json }: { id?: string; name: string; order: number }) =>
  id ? api.put(`categories/${id}`, { json }) : api.post('categories', { json })

export const deleteCategory = (categoryId: string) => api.delete(`categories/${categoryId}`)
