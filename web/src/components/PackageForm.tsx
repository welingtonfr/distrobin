import type { ReactNode } from 'react'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { api, type Package } from '../api'
import { useAction, useCategories } from '../hooks'
import { Field, FormDialog } from './form'

export function PackageForm({ trigger, current }: { trigger: ReactNode; current?: Package }) {
  const categories = useCategories()
  const save = useAction((data: FormData) => {
    const json = Object.fromEntries(data)
    return current ? api.put(`packages/${current.id}`, { json }) : api.post('packages', { json })
  }, 'Pacote salvo')

  return (
    <FormDialog
      title={current ? 'Editar pacote' : 'Novo pacote'}
      trigger={trigger}
      pending={save.isPending}
      onSubmit={save.mutateAsync}
    >
      <Field label="Nome" name="name" defaultValue={current?.name} maxLength={100} required />
      <div className="space-y-2">
        <Label htmlFor="categoryId">Categoria</Label>
        <Select name="categoryId" defaultValue={current?.categoryId} required>
          <SelectTrigger id="categoryId" className="w-full">
            <SelectValue placeholder="Escolha" />
          </SelectTrigger>
          <SelectContent>
            {categories.data?.map((c) => (
              <SelectItem key={c.id} value={c.id}>{c.name}</SelectItem>
            ))}
          </SelectContent>
        </Select>
        {categories.data?.length === 0 && (
          <p className="text-sm text-muted-foreground">Crie uma categoria antes.</p>
        )}
      </div>
    </FormDialog>
  )
}
