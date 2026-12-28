import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router'
import { HighlightCards } from '@/features/versions/components/Highlights'
import { errorMessage } from '@/shared/api'
import { publicDownloadUrl, usePublicBuilds, usePublicPackage } from '../api'
import { Logo } from '../components/Logo'

export function CatalogPackagePage() {
  const { t } = useTranslation()
  const { packageId = '' } = useParams()
  const found = usePublicPackage(packageId)
  const builds = usePublicBuilds(packageId)
  const error = found.error ?? builds.error

  if (error) return <p className="text-destructive">{errorMessage(error)}</p>
  if (!found.data || !builds.data) return <p className="text-muted-foreground">{t('common.loading')}</p>

  return (
    <>
      <Link to="/embed" className="font-mono text-xs text-muted-foreground uppercase hover:text-foreground">
        ← {t('catalog.back')}
      </Link>
      <div className="flex items-center gap-3 pt-4">
        <Logo of={found.data} />
        <h1 className="text-2xl font-semibold tracking-tight">{found.data.name}</h1>
      </div>
      {found.data.description && (
        <p className="pt-2 whitespace-pre-wrap text-muted-foreground">{found.data.description}</p>
      )}
      <HighlightCards versions={builds.data} download={publicDownloadUrl} />
    </>
  )
}
