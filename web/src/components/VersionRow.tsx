import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { api, canTest, isAdmin, platforms, type Status, type Version } from '../api'
import { useAction, useUser } from '../hooks'
import { Field, FormDialog } from './form'
import { PlatformIcon } from './PlatformIcon'

const statusLabel: Record<Status, string> = {
  uploading: 'Envio incompleto',
  waiting: 'Aguardando',
  approved: 'Aprovada',
  refused: 'Recusada',
  expired: 'Expirada',
}

const statusColor: Record<Status, string> = {
  uploading: 'bg-muted-foreground',
  waiting: 'bg-amber-500',
  approved: 'bg-emerald-600',
  refused: 'bg-destructive',
  expired: 'bg-muted-foreground',
}

// espelha as transições da API (version.go)
const actions: Partial<Record<Status, [Status, string][]>> = {
  waiting: [['approved', 'Aprovar'], ['refused', 'Recusar']],
  approved: [['expired', 'Expirar']],
}

export function VersionRow({ version }: { version: Version }) {
  const user = useUser()
  const url = `versions/${version.id}`
  const setStatus = useAction((status: Status) => api.patch(`${url}/status`, { json: { status } }), 'Status atualizado')
  const complete = useAction(() => api.post(`${url}/complete`, { timeout: false }), 'Envio confirmado')
  const edit = useAction((data: FormData) => api.put(url, { json: Object.fromEntries(data) }), 'Versão salva')
  const remove = useAction(() => api.delete(url), 'Versão apagada')

  return (
    <article className="grid gap-4 border-b py-6 sm:grid-cols-[12rem_1fr]">
      <div className="space-y-2 font-mono">
        <h2 className="text-2xl font-semibold break-all">{version.tag}</h2>
        <p className="flex items-center gap-2 text-xs text-muted-foreground uppercase">
          <PlatformIcon platform={version.platform} />
          {platforms[version.platform]}
        </p>
        <p className="flex items-center gap-2 text-xs uppercase">
          <span aria-hidden className={`size-2.5 ${statusColor[version.status]}`} />
          {statusLabel[version.status]}
        </p>
      </div>
      <div className="min-w-0 space-y-3">
        {version.changelog && <p className="text-sm whitespace-pre-wrap">{version.changelog}</p>}
        <p className="font-mono text-xs break-all text-muted-foreground">{version.filename}</p>
        <div className="flex flex-wrap gap-2">
          {version.status !== 'uploading' && (
            <Button size="sm" asChild>
              <a href={`/api/${url}/download`}>Baixar</a>
            </Button>
          )}
          {canTest(user) && (
            <>
              {version.status === 'uploading' && (
                <Button size="sm" variant="outline" disabled={complete.isPending} onClick={() => complete.mutate(undefined)}>
                  Confirmar envio
                </Button>
              )}
              {actions[version.status]?.map(([status, label]) => (
                <Button key={status} size="sm" variant="outline" disabled={setStatus.isPending} onClick={() => setStatus.mutate(status)}>
                  {label}
                </Button>
              ))}
              <FormDialog
                title="Editar versão"
                trigger={<Button size="sm" variant="ghost">Editar</Button>}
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
              title={`Apagar a versão ${version.tag}?`}
              submitLabel="Apagar"
              trigger={<Button size="sm" variant="destructive">Apagar</Button>}
              pending={remove.isPending}
              onSubmit={() => remove.mutateAsync(undefined)}
            />
          )}
        </div>
      </div>
    </article>
  )
}
