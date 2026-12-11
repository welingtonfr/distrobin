import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { api, errorMessage } from '@/shared/api'
import { Field, FormDialog } from '@/shared/components/form'
import { useAction } from '@/shared/hooks/useAction'
import type { PublishKey } from '../api'

export function PublishKeys({ packageId }: { packageId: string }) {
  const { t, i18n } = useTranslation()
  const date = (value: string) => new Date(value).toLocaleDateString(i18n.language)
  const [secret, setSecret] = useState('')
  const [neverExpires, setNeverExpires] = useState(false)
  const keys = useQuery({
    queryKey: ['publishKeys', packageId],
    queryFn: () => api.get(`packages/${packageId}/keys`).json<PublishKey[]>(),
  })
  const create = useAction(async (data: FormData) => {
    const json = { name: data.get('name'), days: Number(data.get('days')), neverExpires: data.has('neverExpires'), autoApprove: data.has('autoApprove') }
    const created = await api.post(`packages/${packageId}/keys`, { json }).json<{ secret: string }>()
    setSecret(created.secret)
    setNeverExpires(false)
  }, t('publishKeys.created'))
  const revoke = useAction((keyId: string) => api.delete(`keys/${keyId}`), t('publishKeys.revoked'))

  return (
    <section aria-label={t('publishKeys.title')}>
      <div className="flex justify-end border-b py-3">
        <FormDialog
          title={t('publishKeys.new')}
          submitLabel={t('common.create')}
          trigger={<Button variant="outline" size="sm">{t('publishKeys.new')}</Button>}
          pending={create.isPending}
          onSubmit={create.mutateAsync}
        >
          <Field label={t('common.name')} name="name" placeholder="GitHub Actions" maxLength={60} required />
          <Field label={t('publishKeys.days')} name="days" type="number" min={1} max={365} defaultValue={90} disabled={neverExpires} required={!neverExpires} />
          <label className="flex items-start gap-2 text-sm">
            <input type="checkbox" name="neverExpires" className="mt-1 accent-primary" checked={neverExpires} onChange={(e) => setNeverExpires(e.target.checked)} />
            <span>
              {t('publishKeys.neverExpires')}
              <span className="block text-muted-foreground">{t('publishKeys.neverExpiresHint')}</span>
            </span>
          </label>
          <label className="flex items-start gap-2 text-sm">
            <input type="checkbox" name="autoApprove" className="mt-1 accent-primary" />
            <span>
              {t('publishKeys.autoApprove')}
              <span className="block text-muted-foreground">
                {t('publishKeys.autoApproveHint')}
              </span>
            </span>
          </label>
        </FormDialog>
      </div>
      {secret && (
        <div role="status" className="my-3 space-y-2 border-2 border-primary p-3">
          <p className="text-sm font-medium">{t('publishKeys.copyNow')}</p>
          <Input readOnly value={secret} aria-label="Key" className="font-mono" onFocus={(e) => e.target.select()} />
          <Button variant="ghost" size="sm" onClick={() => setSecret('')}>{t('publishKeys.copied')}</Button>
        </div>
      )}
      {keys.isError && <p className="py-3 text-destructive">{errorMessage(keys.error)}</p>}
      {keys.data?.length === 0 && <p className="py-3 text-sm text-muted-foreground">{t('publishKeys.empty')}</p>}
      <ul>
        {keys.data?.map((key) => (
          <li key={key.id} className="flex flex-wrap items-center gap-3 border-b py-3 text-sm">
            <span className="mr-auto font-medium">
              {key.name}
              {key.autoApprove && <span className="ml-2 font-mono text-xs text-primary uppercase">{t('publishKeys.autoApproveBadge')}</span>}
            </span>
            <span className="font-mono text-xs text-muted-foreground">
              {key.expiresAt === null
                ? t('publishKeys.noExpiry')
                : t(new Date(key.expiresAt) < new Date() ? 'publishKeys.expiredOn' : 'publishKeys.expires', { date: date(key.expiresAt) })} ·{' '}
              {t('publishKeys.lastUsed', { date: key.lastUsedAt ? date(key.lastUsedAt) : t('publishKeys.never') })}
            </span>
            <FormDialog
              title={t('publishKeys.confirmRevoke', { name: key.name })}
              submitLabel={t('publishKeys.revoke')}
              trigger={<Button variant="destructive" size="sm">{t('publishKeys.revoke')}</Button>}
              pending={revoke.isPending}
              onSubmit={() => revoke.mutateAsync(key.id)}
            />
          </li>
        ))}
      </ul>
    </section>
  )
}
