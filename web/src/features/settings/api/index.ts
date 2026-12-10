import { useQuery } from '@tanstack/react-query'
import { api, uploadImage } from '@/shared/api'

export type Settings = { name: string; color: string; hasLogo: boolean; updatedAt: string }

export const defaultBrandName = 'distrobin'

export const brandLogoUrl = (settings: Settings) => `/api/settings/logo?v=${encodeURIComponent(settings.updatedAt)}`

export const useSettings = () =>
  useQuery({ queryKey: ['settings'], queryFn: () => api.get('settings').json<Settings>() })

export const uploadBrandLogo = (file: File) => uploadImage('settings/logo', file)
