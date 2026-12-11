import { useTranslation } from 'react-i18next'
import { Field, FormDialog } from '@/shared/components/form'
import { useAction } from '@/shared/hooks/useAction'
import { changePassword } from '../api'

export function ChangePassword({ open, onOpenChange }: { open: boolean; onOpenChange: (open: boolean) => void }) {
  const { t } = useTranslation()
  const change = useAction(
    (data: FormData) => changePassword(String(data.get('current')), String(data.get('new'))),
    t('users.passwordChanged'),
  )
  return (
    <FormDialog
      title={t('users.changePassword')}
      open={open}
      onOpenChange={onOpenChange}
      pending={change.isPending}
      onSubmit={change.mutateAsync}
    >
      <Field label={t('users.currentPassword')} name="current" type="password" autoComplete="current-password" maxLength={128} required />
      <Field label={t('users.newPassword')} name="new" type="password" autoComplete="new-password" minLength={8} maxLength={128} required />
    </FormDialog>
  )
}
