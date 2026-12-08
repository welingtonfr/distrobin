import { useTranslation } from 'react-i18next'
import { Navigate } from 'react-router'
import { Button } from '@/components/ui/button'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { isAdmin, useUser } from '@/features/auth/api'
import { api, errorMessage } from '@/shared/api'
import { Field, FormDialog } from '@/shared/components/form'
import { useAction } from '@/shared/hooks/useAction'
import { useCategories, type Category } from '../api'

export function CategoriesPage() {
  const { t } = useTranslation()
  const user = useUser()
  const categories = useCategories()
  const save = useAction(
    ({ id, ...json }: { id?: string; name: string; order: number }) =>
      id ? api.put(`categories/${id}`, { json }) : api.post('categories', { json }),
    t('categories.saved'),
  )
  const remove = useAction((id: string) => api.delete(`categories/${id}`), t('categories.deleted'))

  if (!isAdmin(user)) return <Navigate to="/" replace />

  const form = (trigger: React.ReactNode, category?: Category) => (
    <FormDialog
      title={category ? t('categories.edit') : t('categories.new')}
      trigger={trigger}
      pending={save.isPending}
      onSubmit={(data) => save.mutateAsync({ id: category?.id, name: String(data.get('name')), order: Number(data.get('order')) })}
    >
      <Field label={t('common.name')} name="name" defaultValue={category?.name} maxLength={100} required />
      <Field label={t('categories.orderHint')} name="order" type="number" min={0} max={9999} defaultValue={category?.order ?? 0} required />
    </FormDialog>
  )

  return (
    <>
      <div className="flex items-center justify-between">
        <h1 className="text-3xl font-semibold tracking-tight">{t('categories.title')}</h1>
        {form(<Button>{t('categories.new')}</Button>)}
      </div>
      {categories.isPending && <p className="text-muted-foreground">{t('common.loading')}</p>}
      {categories.isError && <p className="text-destructive">{errorMessage(categories.error)}</p>}
      {categories.data?.length === 0 && <p className="text-muted-foreground">{t('categories.empty')}</p>}
      {!!categories.data?.length && (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="w-20">{t('categories.order')}</TableHead>
              <TableHead>{t('common.name')}</TableHead>
              <TableHead className="text-right">{t('categories.actions')}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {categories.data.map((category) => (
              <TableRow key={category.id}>
                <TableCell className="font-mono">{category.order}</TableCell>
                <TableCell>{category.name}</TableCell>
                <TableCell className="space-x-2 text-right">
                  {form(<Button variant="outline" size="sm">{t('common.edit')}</Button>, category)}
                  <FormDialog
                    title={t('categories.confirmDelete', { name: category.name })}
                    submitLabel={t('common.delete')}
                    trigger={<Button variant="destructive" size="sm">{t('common.delete')}</Button>}
                    pending={remove.isPending}
                    onSubmit={() => remove.mutateAsync(category.id)}
                  />
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </>
  )
}
