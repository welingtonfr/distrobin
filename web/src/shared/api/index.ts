import ky, { isHTTPError } from 'ky'
import i18n from '@/i18n'
import type { en } from '@/i18n/locales/en'

const prefix = '/api'

export const api = ky.create({ prefix, retry: 0 })

export const apiPath = (path: string) => `${prefix}/${path}`

export const imageTypes = 'image/png,image/jpeg,image/webp'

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

export async function uploadImage(path: string, file: File) {
  const { uploadUrl } = await api.post(`${path}/upload`).json<{ uploadUrl: string }>()
  const sent = await fetch(uploadUrl, { method: 'PUT', body: file })
  if (!sent.ok) throw new Error(i18n.t('logo.uploadFailed'))
  await api.post(`${path}/complete`)
}
