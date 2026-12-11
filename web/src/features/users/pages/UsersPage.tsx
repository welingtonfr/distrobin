import { useTranslation } from 'react-i18next'
import { Navigate, useSearchParams } from 'react-router'
import { Button } from '@/components/ui/button'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { isAdmin, useUser } from '@/features/auth/api'
import { errorMessage } from '@/shared/api'
import { canChangeRole, canDelete, useUsers } from '../api'
import { DeleteUser } from '../components/DeleteUser'
import { NewUser } from '../components/NewUser'
import { RoleForm } from '../components/RoleForm'

export function UsersPage() {
  const { t } = useTranslation()
  const actor = useUser()
  const [params, setParams] = useSearchParams()
  const page = Math.max(1, Math.trunc(Number(params.get('page'))) || 1)
  const users = useUsers(page)

  if (!isAdmin(actor)) return <Navigate to="/" replace />

  const pages = users.data ? Math.max(1, Math.ceil(users.data.total / users.data.pageSize)) : 1
  const goTo = (next: number) => setParams({ page: String(next) })

  return (
    <>
      <div className="flex items-center justify-between">
        <h1 className="text-3xl font-semibold tracking-tight">{t('users.title')}</h1>
        <NewUser />
      </div>
      {users.isPending && <p className="text-muted-foreground">{t('common.loading')}</p>}
      {users.isError && <p className="text-destructive">{errorMessage(users.error)}</p>}
      {users.data?.items.length === 0 && <p className="text-muted-foreground">{t('users.empty')}</p>}
      {!!users.data?.items.length && (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{t('common.name')}</TableHead>
              <TableHead>{t('common.email')}</TableHead>
              <TableHead>{t('users.role')}</TableHead>
              <TableHead className="text-right">{t('users.actions')}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {users.data.items.map((user) => (
              <TableRow key={user.id}>
                <TableCell>
                  {user.name}
                  {user.id === actor.id && <span className="ml-2 text-xs text-muted-foreground">({t('users.you')})</span>}
                </TableCell>
                <TableCell>{user.email}</TableCell>
                <TableCell className="font-mono text-xs">{user.role}</TableCell>
                <TableCell className="space-x-2 text-right">
                  {canChangeRole(actor, user) && <RoleForm actor={actor} target={user} />}
                  {canDelete(actor, user) && <DeleteUser target={user} />}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
      {(pages > 1 || page > 1) && (
        <div className="flex items-center justify-end gap-3 text-sm">
          <span className="mr-auto text-muted-foreground">{t('users.pageOf', { page, pages })}</span>
          <Button variant="outline" size="sm" disabled={page <= 1} onClick={() => goTo(Math.min(page - 1, pages))}>
            {t('users.previous')}
          </Button>
          <Button variant="outline" size="sm" disabled={page >= pages} onClick={() => goTo(page + 1)}>
            {t('users.next')}
          </Button>
        </div>
      )}
    </>
  )
}
