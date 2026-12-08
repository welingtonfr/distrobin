import { Navigate } from 'react-router'
import { Button } from '@/components/ui/button'
import { api, uploadBrandLogo } from '../api'
import { Field } from '../components/form'
import { useAction, useSettings, useUser } from '../hooks'

export function SettingsPage() {
  const user = useUser()
  const settings = useSettings()
  const save = useAction((data: FormData) => api.put('settings', { json: Object.fromEntries(data) }), 'Marca salva')
  const upload = useAction((data: FormData) => uploadBrandLogo(data.get('logo') as File), 'Logo atualizado')
  const remove = useAction(() => api.delete('settings/logo'), 'Logo removido')

  if (user.role !== 'superadmin') return <Navigate to="/" replace />
  if (!settings.data) return <p className="text-muted-foreground">{settings.isError ? 'Não foi possível carregar.' : 'Carregando…'}</p>

  const submit = (action: (data: FormData) => void) => (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    action(new FormData(event.currentTarget))
  }

  return (
    <div className="max-w-md space-y-8">
      <h1 className="text-3xl font-semibold tracking-tight">Configurações</h1>
      <form className="space-y-4" onSubmit={submit(save.mutate)}>
        <Field label="Nome" name="name" defaultValue={settings.data.name} placeholder="distrobin" maxLength={40} />
        <Field label="Cor de destaque (#RRGGBB)" name="color" defaultValue={settings.data.color} placeholder="padrão" pattern="#[0-9a-fA-F]{6}" />
        <p className="text-sm text-muted-foreground">Deixe em branco para voltar ao padrão.</p>
        <Button type="submit" disabled={save.isPending}>Salvar</Button>
      </form>
      <form className="space-y-4 border-t pt-6" onSubmit={submit(upload.mutate)}>
        <Field label="Logo (PNG, JPEG ou WebP, até 1 MB)" name="logo" type="file" accept="image/png,image/jpeg,image/webp" required />
        <div className="flex gap-2">
          <Button type="submit" variant="outline" disabled={upload.isPending}>Enviar logo</Button>
          {settings.data.hasLogo && (
            <Button type="button" variant="destructive" disabled={remove.isPending} onClick={() => remove.mutate(undefined)}>
              Remover logo
            </Button>
          )}
        </div>
      </form>
    </div>
  )
}
