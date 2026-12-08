import ky, { isHTTPError } from 'ky'
import i18n from './i18n'
import type { en } from './i18n/locales/en'

export type Role = 'guest' | 'tester' | 'admin' | 'superadmin'
export type User = { id: string; name: string; email: string; role: Role }
export type Category = { id: string; name: string; order: number }
export type Package = { id: string; name: string; categoryId: string; hasLogo: boolean; updatedAt: string }
export type Status = 'uploading' | 'waiting' | 'approved' | 'refused' | 'expired'
export const platforms = { linux: 'Linux', windows: 'Windows', macos: 'macOS', android: 'Android', ios: 'iOS' }
export type Platform = keyof typeof platforms
export type Version = {
  id: string
  tag: string
  platform: Platform
  filename: string
  changelog: string
  uploadedBy: string
  packageId: string
  status: Status
}

// a sessão vai no cookie HttpOnly, enviado sozinho por ser a mesma origem
export const api = ky.create({ prefix: '/api', retry: 0 })

export const canTest = (user: User) => user.role !== 'guest'
export const isAdmin = (user: User) => user.role === 'admin' || user.role === 'superadmin'

type ApiError = { code: keyof typeof en.errors; message: string }

const isApiError = (data: unknown): data is ApiError =>
  typeof data === 'object' && data !== null && 'code' in data && 'message' in data

export function errorMessage(error: unknown) {
  if (isHTTPError(error)) {
    if (!isApiError(error.data)) return i18n.t('errors.internal_error')
    return i18n.t(`errors.${error.data.code}`, { defaultValue: error.data.message })
  }
  return error instanceof Error ? error.message : i18n.t('errors.internal_error')
}

// updatedAt na URL faz o navegador buscar de novo quando o logo muda
export const logoUrl = (p: Package) => `/api/packages/${p.id}/logo?v=${encodeURIComponent(p.updatedAt)}`

export async function uploadLogo(packageId: string, file: File) {
  const { uploadUrl } = await api.post(`packages/${packageId}/logo/upload`).json<{ uploadUrl: string }>()
  const sent = await fetch(uploadUrl, { method: 'PUT', body: file })
  if (!sent.ok) throw new Error(i18n.t('logo.uploadFailed'))
  await api.post(`packages/${packageId}/logo/complete`)
}

export type Settings = { name: string; color: string; hasLogo: boolean; updatedAt: string }

export async function uploadBrandLogo(file: File) {
  const { uploadUrl } = await api.post('settings/logo/upload').json<{ uploadUrl: string }>()
  const sent = await fetch(uploadUrl, { method: 'PUT', body: file })
  if (!sent.ok) throw new Error(i18n.t('logo.uploadFailed'))
  await api.post('settings/logo/complete')
}

export type PublishToken = {
  id: string
  name: string
  autoApprove: boolean
  expiresAt: string
  lastUsedAt: string | null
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
  input: { tag: string; platform: string; changelog: string },
  file: File,
  onProgress: (percent: number) => void,
) {
  const { version, uploadUrl } = await api
    .post(`packages/${packageId}/versions`, { json: { ...input, filename: file.name } })
    .json<{ version: Version; uploadUrl: string }>()
  await putWithProgress(uploadUrl, file, onProgress)
  await api.post(`versions/${version.id}/complete`, { timeout: false })
}
