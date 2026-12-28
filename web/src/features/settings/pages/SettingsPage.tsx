import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import { imageTypes } from '@/shared/api'
import { Field, FormDialog } from '@/shared/components/form'
import { useAction } from '@/shared/hooks/useAction'
import { defaultBrandName, removeBrandLogo, saveSettings, uploadBrandLogo, useSettings } from '../api'

export function SettingsPage() {
  const { t } = useTranslation()
  const settings = useSettings()
  const save = useAction(saveSettings, t('settings.saved'))
  const upload = useAction((data: FormData) => uploadBrandLogo(data.get('logo') as File), t('logo.updated'))
  const remove = useAction(removeBrandLogo, t('settings.logoRemoved'))

  if (!settings.data) return <p className="text-muted-foreground">{settings.isError ? t('settings.loadFailed') : t('common.loading')}</p>

  const submit = (action: (data: FormData) => void) => (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    action(new FormData(event.currentTarget))
  }

  return (
    <div className="max-w-md space-y-8">
      <h1 className="text-3xl font-semibold tracking-tight">{t('settings.title')}</h1>
      <form className="space-y-4" onSubmit={submit(save.mutate)}>
        <Field label={t('common.name')} name="name" defaultValue={settings.data.name} placeholder={defaultBrandName} maxLength={40} />
        <Field label={t('settings.color')} name="color" defaultValue={settings.data.color} placeholder={t('settings.colorPlaceholder')} pattern="#[0-9a-fA-F]{6}" />
        <p className="text-sm text-muted-foreground">{t('settings.blankForDefault')}</p>
        <Button type="submit" disabled={save.isPending}>{t('common.save')}</Button>
      </form>
      <div className="space-y-2 border-t pt-6">
        <form className="space-y-4" onSubmit={submit(upload.mutate)}>
          <Field label={t('settings.logo')} name="logo" type="file" accept={imageTypes} required />
          <Button type="submit" variant="outline" disabled={upload.isPending}>{t('settings.uploadLogo')}</Button>
        </form>
        {settings.data.hasLogo && (
          <FormDialog
            title={t('settings.confirmRemoveLogo')}
            submitLabel={t('settings.removeLogo')}
            trigger={<Button variant="destructive">{t('settings.removeLogo')}</Button>}
            pending={remove.isPending}
            onSubmit={() => remove.mutateAsync(undefined)}
          />
        )}
      </div>
    </div>
  )
}
