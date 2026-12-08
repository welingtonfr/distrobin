import { Navigate } from 'react-router'
import { Button } from '@/components/ui/button'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { api, errorMessage, isAdmin, type Category } from '../api'
import { Field, FormDialog } from '../components/form'
import { useAction, useCategories, useUser } from '../hooks'

export function CategoriesPage() {
  const user = useUser()
  const categories = useCategories()
  const save = useAction(
    ({ id, ...json }: { id?: string; name: string; order: number }) =>
      id ? api.put(`categories/${id}`, { json }) : api.post('categories', { json }),
    'Categoria salva',
  )
  const remove = useAction((id: string) => api.delete(`categories/${id}`), 'Categoria apagada')

  if (!isAdmin(user)) return <Navigate to="/" replace />

  const form = (trigger: React.ReactNode, category?: Category) => (
    <FormDialog
      title={category ? 'Editar categoria' : 'Nova categoria'}
      trigger={trigger}
      pending={save.isPending}
      onSubmit={(data) => save.mutateAsync({ id: category?.id, name: String(data.get('name')), order: Number(data.get('order')) })}
    >
      <Field label="Nome" name="name" defaultValue={category?.name} maxLength={100} required />
      <Field label="Ordem (menor aparece primeiro)" name="order" type="number" min={0} max={9999} defaultValue={category?.order ?? 0} required />
    </FormDialog>
  )

  return (
    <>
      <div className="flex items-center justify-between">
        <h1 className="text-3xl font-semibold tracking-tight">Categorias</h1>
        {form(<Button>Nova categoria</Button>)}
      </div>
      {categories.isPending && <p className="text-muted-foreground">Carregando…</p>}
      {categories.isError && <p className="text-destructive">{errorMessage(categories.error)}</p>}
      {categories.data?.length === 0 && <p className="text-muted-foreground">Nenhuma categoria ainda.</p>}
      {!!categories.data?.length && (
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead className="w-20">Ordem</TableHead>
              <TableHead>Nome</TableHead>
              <TableHead className="text-right">Ações</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {categories.data.map((category) => (
              <TableRow key={category.id}>
                <TableCell className="font-mono">{category.order}</TableCell>
                <TableCell>{category.name}</TableCell>
                <TableCell className="space-x-2 text-right">
                  {form(<Button variant="outline" size="sm">Editar</Button>, category)}
                  <FormDialog
                    title={`Apagar a categoria ${category.name}?`}
                    submitLabel="Apagar"
                    trigger={<Button variant="destructive" size="sm">Apagar</Button>}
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
