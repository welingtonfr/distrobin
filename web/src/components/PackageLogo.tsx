import { Button } from '@/components/ui/button'
import { logoUrl, uploadLogo, type Package } from '../api'
import { useAction } from '../hooks'
import { Field, FormDialog } from './form'

export function PackageLogo({ of }: { of: Package }) {
  // decorativo: o nome do pacote aparece ao lado
  return of.hasLogo ? <img src={logoUrl(of)} alt="" className="size-10 rounded-md object-contain" /> : null
}

export function LogoForm({ packageId }: { packageId: string }) {
  const upload = useAction((data: FormData) => uploadLogo(packageId, data.get('logo') as File), 'Logo atualizado')
  return (
    <FormDialog
      title="Logo do pacote"
      submitLabel="Enviar"
      trigger={<Button variant="outline">Logo</Button>}
      pending={upload.isPending}
      onSubmit={upload.mutateAsync}
    >
      <Field label="Imagem (PNG, JPEG ou WebP, até 1 MB)" name="logo" type="file" accept="image/png,image/jpeg,image/webp" required />
    </FormDialog>
  )
}
