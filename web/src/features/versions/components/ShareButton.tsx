import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { useShare } from '../hooks/useShare'

export function ShareButton({ versionId, variant }: { versionId: string; variant: 'ghost' | 'outline' }) {
  const { t } = useTranslation()
  const share = useShare(versionId)
  return (
    <Button size="sm" variant={variant} disabled={share.isPending} onClick={() => share.mutate()}>
      {t('versions.share')}
    </Button>
  )
}
