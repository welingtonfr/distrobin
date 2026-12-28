import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { imageTypes } from '@/shared/api'
import { Field, FormDialog } from '@/shared/components/form'
import { useAction } from '@/shared/hooks/useAction'
import { uploadLogo } from '../api'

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
      <Field label={t('logo.image')} name="logo" type="file" accept={imageTypes} required />
    </FormDialog>
  )
}
