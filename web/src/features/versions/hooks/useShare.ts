import { useMutation } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { shareLink } from '../api'

export function useShare(versionId: string) {
  const { t, i18n } = useTranslation()
  return useMutation({
    mutationFn: () => shareLink(versionId),
    onSuccess: async (link) => {
      const date = link.expiresAt.toLocaleString(i18n.language)
      try {
        await navigator.clipboard.writeText(link.url)
        toast.success(t('versions.shareCopied', { date }))
      } catch {
        toast(t('versions.shareReady', { date }), { description: link.url, duration: Infinity, closeButton: true })
      }
    },
  })
}
