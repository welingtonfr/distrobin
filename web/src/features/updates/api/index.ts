import { api } from '@/shared/api'

export const savePolicy = (packageId: string, json: { enabled: boolean; identifier: string; publicKey: string }) =>
  api.put(`packages/${packageId}/updates`, { json })

export const updateCheckUrl = (identifier: string) =>
  `${window.location.origin}/api/updates/${identifier}?platform=windows&arch=x64&current=1.0.0`
