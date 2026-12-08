import { Button } from '@/components/ui/button'
import { api } from '../api'
import { useAction } from '../hooks'
import { Field, FormDialog } from './form'

export function NewUser() {
  const create = useAction(
    (data: FormData) => api.post('auth/register', { json: Object.fromEntries(data) }),
    'Usuário cadastrado',
  )
  return (
    <FormDialog
      title="Novo usuário"
      submitLabel="Cadastrar"
      trigger={<Button variant="outline" size="sm">Novo usuário</Button>}
      pending={create.isPending}
      onSubmit={create.mutateAsync}
    >
      <Field label="Nome" name="name" autoComplete="off" required />
      <Field label="E-mail" name="email" type="email" autoComplete="off" required />
      <Field label="Senha" name="password" type="password" autoComplete="new-password" minLength={8} maxLength={128} required />
    </FormDialog>
  )
}
