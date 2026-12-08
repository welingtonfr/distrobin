import { useTranslation } from 'react-i18next'
import type { ReactNode } from 'react'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useCategories } from '@/features/categories/api'
import { api } from '@/shared/api'
import { Field, FormDialog } from '@/shared/components/form'
import { useAction } from '@/shared/hooks/useAction'
import type { Package } from '../api'

export function PackageForm({ trigger, current }: { trigger: ReactNode; current?: Package }) {
  const { t } = useTranslation()
  const categories = useCategories()
  const save = useAction((data: FormData) => {
    const json = Object.fromEntries(data)
    return current ? api.put(`packages/${current.id}`, { json }) : api.post('packages', { json })
  }, t('packages.saved'))

  return (
    <FormDialog
      title={current ? t('packages.edit') : t('packages.new')}
      trigger={trigger}
      pending={save.isPending}
      onSubmit={save.mutateAsync}
    >
      <Field label={t('common.name')} name="name" defaultValue={current?.name} maxLength={100} required />
      <div className="space-y-2">
        <Label htmlFor="categoryId">{t('packages.category')}</Label>
        <Select name="categoryId" defaultValue={current?.categoryId} required>
          <SelectTrigger id="categoryId" className="w-full">
            <SelectValue placeholder={t('common.choose')} />
          </SelectTrigger>
          <SelectContent>
            {categories.data?.map((c) => (
              <SelectItem key={c.id} value={c.id}>{c.name}</SelectItem>
            ))}
          </SelectContent>
        </Select>
        {categories.data?.length === 0 && (
          <p className="text-sm text-muted-foreground">{t('packages.createCategoryFirst')}</p>
        )}
      </div>
    </FormDialog>
  )
}
