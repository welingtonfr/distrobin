import { useQuery } from '@tanstack/react-query'
import { useNavigate, useParams } from 'react-router'
import { Button } from '@/components/ui/button'
import { api, canTest, errorMessage, isAdmin, type Version } from '../api'
import { LogoForm, PackageLogo } from '../components/PackageLogo'
import { PackageForm } from '../components/PackageForm'
import { FormDialog } from '../components/form'
import { PublishTokens } from '../components/PublishTokens'
import { UploadForm } from '../components/UploadForm'
import { VersionRow } from '../components/VersionRow'
import { useAction, usePackages, useUser } from '../hooks'

export function PackagePage() {
  const { packageId = '' } = useParams()
  const user = useUser()
  const navigate = useNavigate()
  const packages = usePackages()
  const versions = useQuery({
    queryKey: ['versions', packageId],
    queryFn: () => api.get(`packages/${packageId}/versions`).json<Version[]>(),
  })
  const remove = useAction(async () => {
    await api.delete(`packages/${packageId}`)
    navigate('/')
  }, 'Pacote apagado')

  const current = packages.data?.find((p) => p.id === packageId)
  if (packages.isPending) return <p className="text-muted-foreground">Carregando…</p>
  if (!current) return <p>Pacote não encontrado.</p>

  return (
    <>
      <div className="flex flex-wrap items-center gap-2">
        <PackageLogo of={current} />
        <h1 className="mr-auto text-3xl font-semibold tracking-tight">{current.name}</h1>
        {canTest(user) && <UploadForm packageId={packageId} />}
        {isAdmin(user) && (
          <>
            <LogoForm packageId={packageId} />
            <PackageForm current={current} trigger={<Button variant="outline">Editar</Button>} />
            <FormDialog
              title={`Apagar o pacote ${current.name}?`}
              submitLabel="Apagar"
              trigger={<Button variant="destructive">Apagar</Button>}
              pending={remove.isPending}
              onSubmit={() => remove.mutateAsync(undefined)}
            />
          </>
        )}
      </div>
      {versions.isPending && <p className="text-muted-foreground">Carregando…</p>}
      {versions.isError && <p className="text-destructive">{errorMessage(versions.error)}</p>}
      {versions.data?.length === 0 && <p className="text-muted-foreground">Nenhuma versão disponível.</p>}
      {!!versions.data?.length && (
        <div className="border-t-2 border-foreground">
          {versions.data.map((v) => <VersionRow key={v.id} version={v} />)}
        </div>
      )}
      {isAdmin(user) && <PublishTokens packageId={packageId} />}
    </>
  )
}
