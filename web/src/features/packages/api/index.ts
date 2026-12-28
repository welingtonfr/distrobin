import { useQuery } from '@tanstack/react-query'
import { api, uploadImage } from '@/shared/api'

export type Package = {
  id: string
  name: string
  description: string
  categoryId: string | null
  hasLogo: boolean
  updatedAt: string
  latestTag?: string
  updatesEnabled: boolean
  publicKey: string
  identifier: string
}

export const usePackages = () =>
  useQuery({ queryKey: ['packages'], queryFn: () => api.get('packages').json<Package[]>() })

// updatedAt na URL faz o navegador buscar de novo quando o logo muda
export const logoUrl = (p: Package) => `/api/packages/${p.id}/logo?v=${encodeURIComponent(p.updatedAt)}`

export const uploadLogo = (packageId: string, file: File) => uploadImage(`packages/${packageId}/logo`, file)

export type PackageInput = { name: string; description: string; categoryId: string | null }

export const savePackage = (input: PackageInput, packageId?: string) =>
  packageId ? api.put(`packages/${packageId}`, { json: input }) : api.post('packages', { json: input })

export const deletePackage = (packageId: string) => api.delete(`packages/${packageId}`)
