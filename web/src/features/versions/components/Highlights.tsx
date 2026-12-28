import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { errorMessage } from '@/shared/api'
import { formatSize, platforms, useHighlights, type Platform, type Version } from '../api'
import { useShare } from '../hooks/useShare'
import { PlatformIcon } from './PlatformIcon'

function visitorPlatform(): Platform | undefined {
  const agent = navigator.userAgent
  if (/android/i.test(agent)) return 'android'
  if (/iphone|ipad|ipod/i.test(agent)) return 'ios'
  if (/windows/i.test(agent)) return 'windows'
  if (/mac os/i.test(agent)) return 'macos'
  if (/linux/i.test(agent)) return 'linux'
}

const slot = (v: Highlight) => `${v.platform}/${v.arch}/${v.format ?? ''}`

const newestFirst = (a: Highlight, b: Highlight) => Number(b.stable) - Number(a.stable) || b.id.localeCompare(a.id)

function byPlatform(versions: Highlight[], preferred?: Platform) {
  return (Object.keys(platforms) as Platform[])
    .map((platform) => ({ platform, builds: versions.filter((v) => v.platform === platform).sort(newestFirst) }))
    .filter((group) => group.builds.length > 0)
    .sort((a, b) => Number(b.platform === preferred) - Number(a.platform === preferred))
}

function Channel({ stable }: { stable: boolean }) {
  const { t } = useTranslation()
  return (
    <span
      className={`px-2 py-0.5 font-mono text-xs uppercase ${stable ? 'bg-primary text-primary-foreground' : 'border text-muted-foreground'}`}
    >
      {t(stable ? 'versions.stable' : 'versions.latestApproved')}
    </span>
  )
}

export type Highlight = Pick<Version, 'id' | 'tag' | 'platform' | 'arch' | 'format' | 'size' | 'changelog' | 'stable'>

type Links = { download: (id: string) => string; shareable?: boolean }

function ShareButton({ versionId }: { versionId: string }) {
  const { t } = useTranslation()
  const share = useShare(versionId)
  return (
    <Button size="sm" variant="ghost" disabled={share.isPending} onClick={() => share.mutate()}>
      {t('versions.share')}
    </Button>
  )
}

function Build({ version, headline, newer, download, shareable }: Links & { version: Highlight; headline: string; newer?: Highlight }) {
  const { t, i18n } = useTranslation()
  const details = [
    version.arch === 'universal' ? t('versions.universal') : version.arch,
    version.format,
    version.size !== undefined && formatSize(version.size, i18n.language),
  ].filter(Boolean)

  return (
    <li className="flex flex-wrap items-center gap-2 border-t pt-3">
      <div className="mr-auto min-w-0 font-mono text-xs">
        <p className="uppercase">{details.join(' · ')}</p>
        {version.tag !== headline && (
          <p className="mt-1 flex flex-wrap items-center gap-2 break-all text-muted-foreground">
            {version.tag}
            <Channel stable={version.stable} />
          </p>
        )}
      </div>
      {shareable && <ShareButton versionId={version.id} />}
      <Button size="sm" asChild>
        <a href={download(version.id)}>{t('versions.download')}</a>
      </Button>
      {newer && (
        <p className="flex w-full flex-wrap items-center gap-2 bg-muted px-3 py-2 font-mono text-xs">
          <span className="mr-auto break-all">{t('versions.newer', { tag: newer.tag })}</span>
          <a className="text-primary uppercase underline-offset-4 hover:underline" href={download(newer.id)}>
            {t('versions.download')}
          </a>
        </p>
      )}
    </li>
  )
}

function PlatformCard({ platform, builds, featured, ...links }: Links & { platform: Platform; builds: Highlight[]; featured: boolean }) {
  const { t } = useTranslation()
  const primary = builds.filter((v) => builds.find((other) => slot(other) === slot(v)) === v)
  const newerThan = (v: Highlight) => builds.find((other) => slot(other) === slot(v) && other.id > v.id)
  const [head] = primary

  return (
    <article
      className={`relative flex flex-col gap-4 overflow-hidden border p-6 ${
        featured ? 'border-primary bg-linear-to-br from-primary/15 via-card to-card md:col-span-2 md:p-10' : 'bg-card'
      }`}
    >
      <div aria-hidden className="absolute -top-6 -right-6 text-primary opacity-10 [&>svg]:size-40">
        <PlatformIcon platform={platform} />
      </div>
      <header className="space-y-3">
        <p className="flex items-center gap-2 font-mono text-xs text-muted-foreground uppercase">
          <PlatformIcon platform={platform} />
          {platforms[platform]}
          {featured && <span className="text-primary">{t('versions.yourSystem')}</span>}
        </p>
        <div className="flex flex-wrap items-center gap-3">
          <h2 className={`font-mono font-semibold break-all ${featured ? 'text-5xl md:text-6xl' : 'text-3xl'}`}>
            {head.tag}
          </h2>
          <Channel stable={head.stable} />
        </div>
      </header>
      {head.changelog && (
        <p className={`text-sm whitespace-pre-wrap text-muted-foreground ${featured ? 'line-clamp-6' : 'line-clamp-3'}`}>
          {head.changelog}
        </p>
      )}
      <ul className="mt-auto space-y-3">
        {primary.map((v) => (
          <Build key={v.id} version={v} headline={head.tag} newer={newerThan(v)} {...links} />
        ))}
      </ul>
    </article>
  )
}

export function HighlightCards({ versions, ...links }: Links & { versions: Highlight[] }) {
  const { t } = useTranslation()
  const preferred = visitorPlatform()

  if (versions.length === 0) return <p className="py-6 text-muted-foreground">{t('versions.noApproved')}</p>

  return (
    <div className="grid gap-4 pt-6 md:grid-cols-2">
      {byPlatform(versions, preferred).map((group) => (
        <PlatformCard key={group.platform} {...group} {...links} featured={group.platform === preferred} />
      ))}
    </div>
  )
}

export function Highlights({ packageId }: { packageId: string }) {
  const { t } = useTranslation()
  const highlights = useHighlights(packageId)

  if (highlights.isPending) return <p className="py-6 text-muted-foreground">{t('common.loading')}</p>
  if (highlights.isError) return <p className="py-6 text-destructive">{errorMessage(highlights.error)}</p>

  return <HighlightCards versions={highlights.data} download={(id) => `/api/versions/${id}/download`} shareable />
}
