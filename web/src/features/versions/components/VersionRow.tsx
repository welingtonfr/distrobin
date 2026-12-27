import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { canTest, isAdmin, useUser } from '@/features/auth/api'
import { api } from '@/shared/api'
import { Field, FormDialog } from '@/shared/components/form'
import { useAction } from '@/shared/hooks/useAction'
import { formatSize, platforms, type Status, type Version } from '../api'
import { useShare } from '../hooks/useShare'
import { PlatformIcon } from './PlatformIcon'

const statusColor: Record<Status, string> = {
  uploading: 'bg-muted-foreground',
  waiting: 'bg-amber-500',
  approved: 'bg-emerald-600',
  refused: 'bg-destructive',
  expired: 'bg-muted-foreground',
}

// espelha as transições da API (version.go)
const actions: Partial<Record<Status, [Status, 'approve' | 'refuse' | 'expire'][]>> = {
  waiting: [['approved', 'approve'], ['refused', 'refuse']],
  approved: [['expired', 'expire']],
}

export function VersionRow({ version }: { version: Version }) {
  const { t, i18n } = useTranslation()
  const user = useUser()
  const url = `versions/${version.id}`
  const setStatus = useAction((status: Status) => api.patch(`${url}/status`, { json: { status } }), t('versions.statusUpdated'))
  const complete = useAction(() => api.post(`${url}/complete`, { timeout: false }), t('versions.uploadConfirmed'))
  const edit = useAction((data: FormData) => api.put(url, { json: Object.fromEntries(data) }), t('versions.saved'))
  const remove = useAction(() => api.delete(url), t('versions.deleted'))
  const stable = useAction((next: boolean) => api.put(`${url}/stable`, { json: { stable: next } }), t('versions.stableUpdated'))
  const share = useShare(version.id)

  return (
    <article className="grid gap-4 border-b py-6 sm:grid-cols-[12rem_1fr]">
      <div className="space-y-2 font-mono">
        <h2 className="text-2xl font-semibold break-all">{version.tag}</h2>
        <p className="flex items-center gap-2 text-xs text-muted-foreground uppercase">
          <PlatformIcon platform={version.platform} />
          {platforms[version.platform]}
          {version.arch !== 'universal' && ` · ${version.arch}`}
          {version.format && ` · ${version.format}`}
        </p>
        <p className="flex items-center gap-2 text-xs uppercase">
          <span aria-hidden className={`size-2.5 ${statusColor[version.status]}`} />
          {t(`versions.status.${version.status}`)}
        </p>
        {version.stable && (
          <p
            className={`inline-block px-2 py-0.5 text-xs uppercase ${version.status === 'approved' ? 'bg-primary text-primary-foreground' : 'border text-muted-foreground'}`}
          >
            {t(version.status === 'approved' ? 'versions.stable' : 'versions.stableOnApproval')}
          </p>
        )}
      </div>
      <div className="min-w-0 space-y-3">
        {version.changelog && <p className="text-sm whitespace-pre-wrap">{version.changelog}</p>}
        <p className="font-mono text-xs break-all text-muted-foreground">
          {version.filename}
          {version.size !== undefined &&
            ` · ${formatSize(version.size, i18n.language)}`}
        </p>
        {version.sha256 && (
          <p className="font-mono text-xs break-all text-muted-foreground">
            SHA-256 {version.sha256}
            {version.signature && <span className="ml-2 text-primary uppercase">{t('versions.signed')}</span>}
          </p>
        )}
        <div className="flex flex-wrap gap-2">
          {version.status !== 'uploading' && (
            <Button size="sm" asChild>
              <a href={`/api/${url}/download`}>{t('versions.download')}</a>
            </Button>
          )}
          {version.status !== 'uploading' && (
            <Button size="sm" variant="outline" disabled={share.isPending} onClick={() => share.mutate()}>
              {t('versions.share')}
            </Button>
          )}
          {canTest(user) && (
            <>
              {version.status === 'uploading' && (
                <Button size="sm" variant="outline" disabled={complete.isPending} onClick={() => complete.mutate(undefined)}>
                  {t('versions.confirmUpload')}
                </Button>
              )}
              {actions[version.status]?.map(([status, action]) => (
                <Button key={status} size="sm" variant="outline" disabled={setStatus.isPending} onClick={() => setStatus.mutate(status)}>
                  {t(`versions.action.${action}`)}
                </Button>
              ))}
              {(version.status === 'approved' || version.stable) && (
                <Button size="sm" variant="outline" disabled={stable.isPending} onClick={() => stable.mutate(!version.stable)}>
                  {t(version.stable ? 'versions.unmarkStable' : 'versions.markStable')}
                </Button>
              )}
              <FormDialog
                title={t('versions.edit')}
                trigger={<Button size="sm" variant="ghost">{t('common.edit')}</Button>}
                pending={edit.isPending}
                onSubmit={edit.mutateAsync}
              >
                <Field label="Tag" name="tag" defaultValue={version.tag} maxLength={50} required />
                <div className="space-y-2">
                  <Label htmlFor="changelog">Changelog</Label>
                  <Textarea id="changelog" name="changelog" defaultValue={version.changelog} maxLength={10000} />
                </div>
              </FormDialog>
            </>
          )}
          {isAdmin(user) && (
            <FormDialog
              title={t('versions.confirmDelete', { tag: version.tag })}
              submitLabel={t('common.delete')}
              trigger={<Button size="sm" variant="destructive">{t('common.delete')}</Button>}
              pending={remove.isPending}
              onSubmit={() => remove.mutateAsync(undefined)}
            />
          )}
        </div>
      </div>
    </article>
  )
}
