import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import type { User } from '@/features/auth/api'
import { FormDialog } from '@/shared/components/form'
import { useAction } from '@/shared/hooks/useAction'
import { assignableRoles, setRole } from '../api'

export function RoleForm({ actor, target }: { actor: User; target: User }) {
  const { t } = useTranslation()
  const change = useAction((data: FormData) => setRole(target.id, String(data.get('role'))), t('users.roleChanged'))

  return (
    <FormDialog
      title={t('users.changeRoleOf', { name: target.name })}
      trigger={<Button variant="outline" size="sm">{t('users.changeRole')}</Button>}
      pending={change.isPending}
      onSubmit={change.mutateAsync}
    >
      <div className="space-y-2">
        <Label htmlFor="role">{t('users.role')}</Label>
        <Select name="role" defaultValue={target.role} required>
          <SelectTrigger id="role" className="w-full">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {assignableRoles(actor).map((role) => (
              <SelectItem key={role} value={role}>{role}</SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
    </FormDialog>
  )
}
