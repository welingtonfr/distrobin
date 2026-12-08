import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { api } from '@/shared/api'
import { Field, FormDialog } from '@/shared/components/form'
import { useAction } from '@/shared/hooks/useAction'

export function NewUser() {
  const { t } = useTranslation()
  const create = useAction(
    (data: FormData) => api.post('auth/register', { json: Object.fromEntries(data) }),
    t('users.registered'),
  )
  return (
    <FormDialog
      title={t('users.new')}
      submitLabel={t('users.register')}
      trigger={<Button variant="outline" size="sm">{t('users.new')}</Button>}
      pending={create.isPending}
      onSubmit={create.mutateAsync}
    >
      <Field label={t('common.name')} name="name" autoComplete="off" required />
      <Field label={t('common.email')} name="email" type="email" autoComplete="off" required />
      <Field label={t('common.password')} name="password" type="password" autoComplete="new-password" minLength={8} maxLength={128} required />
    </FormDialog>
  )
}
