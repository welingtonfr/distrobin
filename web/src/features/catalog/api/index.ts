import { useQuery } from '@tanstack/react-query'
import type { Highlight } from '@/features/versions/components/Highlights'
import { api } from '@/shared/api'
import { embedToken } from '@/shared/embed'

export type PublicPackage = {
  id: string
  name: string
  description: string
  hasLogo: boolean
  category: string
  latestTag: string
  updatedAt: string
}

const get = <T>(path: string) => api.get(`embed/${path}`, { searchParams: { token: embedToken } }).json<T>()

export const usePublicPackages = () =>
  useQuery({ queryKey: ['embed', 'packages'], queryFn: () => get<PublicPackage[]>('packages') })

export const usePublicPackage = (packageId: string) =>
  useQuery({
    queryKey: ['embed', 'packages', packageId],
    queryFn: () => get<PublicPackage>(`packages/${packageId}`),
  })

export const usePublicBuilds = (packageId: string) =>
  useQuery({
    queryKey: ['embed', 'builds', packageId],
    queryFn: () => get<Highlight[]>(`packages/${packageId}/versions`),
  })

export const publicLogoUrl = (p: PublicPackage) =>
  `/api/embed/packages/${p.id}/logo?${new URLSearchParams({ token: embedToken, v: p.updatedAt })}`

export const publicDownloadUrl = (versionId: string) =>
  `/api/embed/versions/${versionId}/download?${new URLSearchParams({ token: embedToken })}`
