import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { api, errorMessage } from '@/shared/api'
import { Field, FormDialog } from '@/shared/components/form'
import { useAction } from '@/shared/hooks/useAction'
import type { PublishToken } from '../api'

export function PublishTokens({ packageId }: { packageId: string }) {
  const { t, i18n } = useTranslation()
  const date = (value: string) => new Date(value).toLocaleDateString(i18n.language)
  const [secret, setSecret] = useState('')
  const tokens = useQuery({
    queryKey: ['tokens', packageId],
    queryFn: () => api.get(`packages/${packageId}/tokens`).json<PublishToken[]>(),
  })
  const create = useAction(async (data: FormData) => {
    const json = { name: data.get('name'), days: Number(data.get('days')), autoApprove: data.has('autoApprove') }
    const created = await api.post(`packages/${packageId}/tokens`, { json }).json<{ secret: string }>()
    setSecret(created.secret)
  }, t('tokens.created'))
  const revoke = useAction((tokenId: string) => api.delete(`tokens/${tokenId}`), t('tokens.revoked'))

  return (
    <section aria-labelledby="tokens" className="pt-6">
      <div className="flex items-center justify-between border-b-2 border-foreground pb-2">
        <h2 id="tokens" className="font-mono text-sm font-semibold tracking-widest uppercase">{t('tokens.title')}</h2>
        <FormDialog
          title={t('tokens.new')}
          submitLabel={t('common.create')}
          trigger={<Button variant="outline" size="sm">{t('tokens.new')}</Button>}
          pending={create.isPending}
          onSubmit={create.mutateAsync}
        >
          <Field label={t('common.name')} name="name" placeholder="GitHub Actions" maxLength={60} required />
          <Field label={t('tokens.days')} name="days" type="number" min={1} max={365} defaultValue={90} required />
          <label className="flex items-start gap-2 text-sm">
            <input type="checkbox" name="autoApprove" className="mt-1 accent-primary" />
            <span>
              {t('tokens.autoApprove')}
              <span className="block text-muted-foreground">
                {t('tokens.autoApproveHint')}
              </span>
            </span>
          </label>
        </FormDialog>
      </div>
      {secret && (
        <div role="status" className="my-3 space-y-2 border-2 border-primary p-3">
          <p className="text-sm font-medium">{t('tokens.copyNow')}</p>
          <Input readOnly value={secret} aria-label="Token" className="font-mono" onFocus={(e) => e.target.select()} />
          <Button variant="ghost" size="sm" onClick={() => setSecret('')}>{t('tokens.copied')}</Button>
        </div>
      )}
      {tokens.isError && <p className="py-3 text-destructive">{errorMessage(tokens.error)}</p>}
      {tokens.data?.length === 0 && <p className="py-3 text-sm text-muted-foreground">{t('tokens.empty')}</p>}
      <ul>
        {tokens.data?.map((token) => (
          <li key={token.id} className="flex flex-wrap items-center gap-3 border-b py-3 text-sm">
            <span className="mr-auto font-medium">
              {token.name}
              {token.autoApprove && <span className="ml-2 font-mono text-xs text-primary uppercase">{t('tokens.autoApproveBadge')}</span>}
            </span>
            <span className="font-mono text-xs text-muted-foreground">
              {t(new Date(token.expiresAt) < new Date() ? 'tokens.expiredOn' : 'tokens.expires', { date: date(token.expiresAt) })} ·{' '}
              {t('tokens.lastUsed', { date: token.lastUsedAt ? date(token.lastUsedAt) : t('tokens.never') })}
            </span>
            <FormDialog
              title={t('tokens.confirmRevoke', { name: token.name })}
              submitLabel={t('tokens.revoke')}
              trigger={<Button variant="destructive" size="sm">{t('tokens.revoke')}</Button>}
              pending={revoke.isPending}
              onSubmit={() => revoke.mutateAsync(token.id)}
            />
          </li>
        ))}
      </ul>
    </section>
  )
}
