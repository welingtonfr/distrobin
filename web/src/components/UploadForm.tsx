import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { platforms, uploadVersion } from '../api'
import { useAction } from '../hooks'
import { Field, FormDialog } from './form'

export function UploadForm({ packageId }: { packageId: string }) {
  const upload = useAction((data: FormData) => {
    const file = data.get('file') as File
    // mesmo limite da API; evita subir meio giga para ser recusado no fim
    if (file.size > 500 * 1024 * 1024) throw new Error('O arquivo passa de 500 MB.')
    const text = (name: string) => String(data.get(name) ?? '')
    return uploadVersion(
      packageId,
      { tag: text('tag'), platform: text('platform'), changelog: text('changelog') },
      file,
    )
  }, 'Versão enviada, aguardando aprovação')

  return (
    <FormDialog
      title="Enviar versão"
      submitLabel="Enviar"
      trigger={<Button>Enviar versão</Button>}
      pending={upload.isPending}
      onSubmit={upload.mutateAsync}
    >
      <Field label="Tag" name="tag" placeholder="1.0.0" maxLength={50} required />
      <div className="space-y-2">
        <Label htmlFor="platform">Plataforma</Label>
        <Select name="platform" required>
          <SelectTrigger id="platform" className="w-full">
            <SelectValue placeholder="Escolha" />
          </SelectTrigger>
          <SelectContent>
            {Object.entries(platforms).map(([value, label]) => (
              <SelectItem key={value} value={value}>{label}</SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
      <div className="space-y-2">
        <Label htmlFor="changelog">Changelog</Label>
        <Textarea id="changelog" name="changelog" maxLength={10000} />
      </div>
      <Field label="Arquivo" name="file" type="file" required />
    </FormDialog>
  )
}
