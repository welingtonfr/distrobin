import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import type { User } from '@/features/auth/api'
import { FormDialog } from '@/shared/components/form'
import { useAction } from '@/shared/hooks/useAction'
import { deleteUser } from '../api'

export function DeleteUser({ target }: { target: User }) {
  const { t } = useTranslation()
  const remove = useAction(() => deleteUser(target.id), t('users.deleted'))
  return (
    <FormDialog
      title={t('users.confirmDelete', { name: target.name })}
      submitLabel={t('users.delete')}
      trigger={<Button variant="destructive" size="sm">{t('users.delete')}</Button>}
      pending={remove.isPending}
      onSubmit={() => remove.mutateAsync(undefined)}
    />
  )
}
