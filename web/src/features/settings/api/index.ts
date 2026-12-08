import { useQuery } from '@tanstack/react-query'
import { api, uploadImage } from '@/shared/api'

export type Settings = { name: string; color: string; hasLogo: boolean; updatedAt: string }

export const useSettings = () =>
  useQuery({ queryKey: ['settings'], queryFn: () => api.get('settings').json<Settings>() })

export const uploadBrandLogo = (file: File) => uploadImage('settings/logo', file)
