import { useTranslation } from 'react-i18next'
import type { ReactNode } from 'react'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useCategories } from '@/features/categories/api'
import { api } from '@/shared/api'
import { Field, FormDialog } from '@/shared/components/form'
import { useAction } from '@/shared/hooks/useAction'
import type { Package } from '../api'

const noCategory = 'none'

export function PackageForm({ trigger, current }: { trigger: ReactNode; current?: Package }) {
  const { t } = useTranslation()
  const categories = useCategories()
  const save = useAction((data: FormData) => {
    const categoryId = data.get('categoryId')
    const json = { name: data.get('name'), description: data.get('description'), categoryId: categoryId === noCategory ? null : categoryId }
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
        <Label htmlFor="description">{t('packages.about')}</Label>
        <Textarea id="description" name="description" defaultValue={current?.description} maxLength={2000} />
        <p className="text-xs text-muted-foreground">{t('packages.aboutHint')}</p>
      </div>
      <div className="space-y-2">
        <Label htmlFor="categoryId">{t('packages.category')}</Label>
        <Select name="categoryId" defaultValue={current?.categoryId ?? noCategory}>
          <SelectTrigger id="categoryId" className="w-full">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value={noCategory}>{t('packages.uncategorized')}</SelectItem>
            {categories.data?.map((c) => (
              <SelectItem key={c.id} value={c.id}>{c.name}</SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
    </FormDialog>
  )
}
