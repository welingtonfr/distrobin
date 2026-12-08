import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { Field, FormDialog } from '@/shared/components/form'
import { useAction } from '@/shared/hooks/useAction'
import { logoUrl, uploadLogo, type Package } from '../api'

export function PackageLogo({ of }: { of: Package }) {
  // decorativo: o nome do pacote aparece ao lado
  return of.hasLogo ? <img src={logoUrl(of)} alt="" className="size-10 rounded-md object-contain" /> : null
}

export function LogoForm({ packageId }: { packageId: string }) {
  const { t } = useTranslation()
  const upload = useAction((data: FormData) => uploadLogo(packageId, data.get('logo') as File), t('logo.updated'))
  return (
    <FormDialog
      title={t('logo.title')}
      submitLabel={t('common.send')}
      trigger={<Button variant="outline">{t('logo.button')}</Button>}
      pending={upload.isPending}
      onSubmit={upload.mutateAsync}
    >
      <Field label={t('logo.image')} name="logo" type="file" accept="image/png,image/jpeg,image/webp" required />
    </FormDialog>
  )
}
