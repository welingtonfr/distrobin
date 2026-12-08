import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { api, errorMessage, type PublishToken } from '../api'
import { useAction } from '../hooks'
import { Field, FormDialog } from './form'

const date = (value: string) => new Date(value).toLocaleDateString('pt-BR')

export function PublishTokens({ packageId }: { packageId: string }) {
  const [secret, setSecret] = useState('')
  const tokens = useQuery({
    queryKey: ['tokens', packageId],
    queryFn: () => api.get(`packages/${packageId}/tokens`).json<PublishToken[]>(),
  })
  const create = useAction(async (data: FormData) => {
    const json = { name: data.get('name'), days: Number(data.get('days')), autoApprove: data.has('autoApprove') }
    const created = await api.post(`packages/${packageId}/tokens`, { json }).json<{ secret: string }>()
    setSecret(created.secret)
  }, 'Token criado')
  const revoke = useAction((tokenId: string) => api.delete(`tokens/${tokenId}`), 'Token revogado')

  return (
    <section aria-labelledby="tokens" className="pt-6">
      <div className="flex items-center justify-between border-b-2 border-foreground pb-2">
        <h2 id="tokens" className="font-mono text-sm font-semibold tracking-widest uppercase">Tokens de publicação</h2>
        <FormDialog
          title="Novo token"
          submitLabel="Criar"
          trigger={<Button variant="outline" size="sm">Novo token</Button>}
          pending={create.isPending}
          onSubmit={create.mutateAsync}
        >
          <Field label="Nome" name="name" placeholder="GitHub Actions" maxLength={60} required />
          <Field label="Validade em dias" name="days" type="number" min={1} max={365} defaultValue={90} required />
          <label className="flex items-start gap-2 text-sm">
            <input type="checkbox" name="autoApprove" className="mt-1 accent-primary" />
            <span>
              Aprovar automaticamente
              <span className="block text-muted-foreground">
                Quem tiver o token publica direto para os usuários, sem revisão.
              </span>
            </span>
          </label>
        </FormDialog>
      </div>
      {secret && (
        <div role="status" className="my-3 space-y-2 border-2 border-primary p-3">
          <p className="text-sm font-medium">Copie agora: este token não será mostrado de novo.</p>
          <Input readOnly value={secret} aria-label="Token" className="font-mono" onFocus={(e) => e.target.select()} />
          <Button variant="ghost" size="sm" onClick={() => setSecret('')}>Já copiei</Button>
        </div>
      )}
      {tokens.isError && <p className="py-3 text-destructive">{errorMessage(tokens.error)}</p>}
      {tokens.data?.length === 0 && <p className="py-3 text-sm text-muted-foreground">Nenhum token.</p>}
      <ul>
        {tokens.data?.map((t) => (
          <li key={t.id} className="flex flex-wrap items-center gap-3 border-b py-3 text-sm">
            <span className="mr-auto font-medium">
              {t.name}
              {t.autoApprove && <span className="ml-2 font-mono text-xs text-primary uppercase">aprova sozinho</span>}
            </span>
            <span className="font-mono text-xs text-muted-foreground">
              {new Date(t.expiresAt) < new Date() ? 'expirado em' : 'expira'} {date(t.expiresAt)} · uso:{' '}
              {t.lastUsedAt ? date(t.lastUsedAt) : 'nunca'}
            </span>
            <FormDialog
              title={`Revogar o token ${t.name}?`}
              submitLabel="Revogar"
              trigger={<Button variant="destructive" size="sm">Revogar</Button>}
              pending={revoke.isPending}
              onSubmit={() => revoke.mutateAsync(t.id)}
            />
          </li>
        ))}
      </ul>
    </section>
  )
}
