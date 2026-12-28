import { useQuery } from '@tanstack/react-query'
import { api } from '@/shared/api'

export type PublishKey = {
  id: string
  name: string
  autoApprove: boolean
  expiresAt: string | null
  lastUsedAt: string | null
}

export const usePublishKeys = (packageId: string) =>
  useQuery({
    queryKey: ['publishKeys', packageId],
    queryFn: () => api.get(`packages/${packageId}/keys`).json<PublishKey[]>(),
  })

export const createPublishKey = (
  packageId: string,
  json: { name: string; days: number; neverExpires: boolean; autoApprove: boolean },
) => api.post(`packages/${packageId}/keys`, { json }).json<{ secret: string }>()

export const revokePublishKey = (keyId: string) => api.delete(`keys/${keyId}`)
