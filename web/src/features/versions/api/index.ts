import { useInfiniteQuery, useQuery } from '@tanstack/react-query'
import i18n from '@/i18n'
import { api } from '@/shared/api'

export type Status = 'uploading' | 'waiting' | 'approved' | 'refused' | 'expired'
export const platforms = { linux: 'Linux', windows: 'Windows', macos: 'macOS', android: 'Android', ios: 'iOS' }
export type Platform = keyof typeof platforms
export const architectures = ['universal', 'x64', 'arm64'] as const
export type Arch = (typeof architectures)[number]
export type Version = {
  id: string
  tag: string
  platform: Platform
  arch: Arch
  format?: string
  size?: number
  sha256?: string
  signature?: string
  filename: string
  changelog: string
  uploadedBy: string
  packageId: string
  status: Status
  stable: boolean
  next?: Status[]
}

export type Highlight = Pick<Version, 'id' | 'tag' | 'platform' | 'arch' | 'format' | 'size' | 'changelog' | 'stable'>

export const downloadUrl = (versionId: string) => `/api/versions/${versionId}/download`

export const setStatus = (versionId: string, status: Status) => api.patch(`versions/${versionId}/status`, { json: { status } })

export const setStable = (versionId: string, stable: boolean) => api.put(`versions/${versionId}/stable`, { json: { stable } })

export const completeUpload = (versionId: string) => api.post(`versions/${versionId}/complete`, { timeout: false })

export const editVersion = (versionId: string, data: FormData) =>
  api.put(`versions/${versionId}`, { json: Object.fromEntries(data) })

export const deleteVersion = (versionId: string) => api.delete(`versions/${versionId}`)

type Share = { code: string; expiresAt: string }

export const formatSize = (bytes: number, language: string) =>
  new Intl.NumberFormat(language, { style: 'unit', unit: 'megabyte', maximumFractionDigits: 2 }).format(bytes / 1024 ** 2)

export async function shareLink(versionId: string) {
  const share = await api.post(`versions/${versionId}/share`).json<Share>()
  return { url: `${location.origin}/api/share/${share.code}`, expiresAt: new Date(share.expiresAt) }
}

type VersionPage = { items: Version[]; next?: string }

const versionsPageSize = 30

export function useVersions(packageId: string) {
  return useInfiniteQuery({
    queryKey: ['versions', packageId],
    initialPageParam: '',
    queryFn: ({ pageParam }) =>
      api
        .get(`packages/${packageId}/versions`, { searchParams: { limit: versionsPageSize, before: pageParam } })
        .json<VersionPage>(),
    getNextPageParam: (last) => last.next,
    select: (data) => data.pages.flatMap((page) => page.items),
  })
}

export function useHighlights(packageId: string) {
  return useQuery({
    queryKey: ['highlights', packageId],
    queryFn: () => api.get(`packages/${packageId}/versions/highlights`).json<Version[]>(),
  })
}

function putWithProgress(url: string, file: File, onProgress: (percent: number) => void) {
  return new Promise<void>((resolve, reject) => {
    const request = new XMLHttpRequest()
    const fail = () => reject(new Error(i18n.t('versions.uploadFailed')))
    request.upload.onprogress = (event) => {
      if (event.lengthComputable) onProgress(Math.round((event.loaded / event.total) * 100))
    }
    request.onload = () => (request.status >= 200 && request.status < 300 ? resolve() : fail())
    request.onerror = fail
    request.onabort = fail
    request.open('PUT', url)
    request.send(file)
  })
}

export async function uploadVersion(
  packageId: string,
  input: { tag: string; platform: string; arch: string; changelog: string },
  file: File,
  onProgress: (percent: number) => void,
) {
  const { version, uploadUrl } = await api
    .post(`packages/${packageId}/versions`, { json: { ...input, filename: file.name } })
    .json<{ version: Version; uploadUrl: string }>()
  await putWithProgress(uploadUrl, file, onProgress)
  await completeUpload(version.id)
}
