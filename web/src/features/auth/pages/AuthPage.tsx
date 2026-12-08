import { useTranslation } from 'react-i18next'
import { useQueryClient } from '@tanstack/react-query'
import { useNavigate } from 'react-router'
import { Button } from '@/components/ui/button'
import { api } from '@/shared/api'
import { Brand } from '@/features/settings/components/Brand'
import { ThemeToggle } from '@/shared/components/ThemeToggle'
import { LanguageSelect } from '@/shared/components/LanguageSelect'
import { Field } from '@/shared/components/form'
import { useAction } from '@/shared/hooks/useAction'

export function AuthPage() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const client = useQueryClient()
  const submit = useAction(async (form: FormData) => {
    await api.post('auth/login', { json: Object.fromEntries(form) })
    client.clear()
    navigate('/')
  }, t('auth.welcome'))

  return (
    <main className="grid min-h-svh md:grid-cols-2">
      <div className="flex flex-col justify-end gap-3 bg-foreground p-8 text-background md:p-12">
        <p className="font-mono text-4xl font-semibold md:text-6xl">
          <Brand large />
        </p>
        <p className="font-mono text-sm">linux · windows · macos · android · ios</p>
      </div>
      <div className="relative flex items-center justify-center p-8">
        <div className="absolute top-4 right-4 flex items-center gap-2">
          <LanguageSelect />
          <ThemeToggle />
        </div>
        <form
          className="w-full max-w-xs space-y-4"
          onSubmit={(event) => {
            event.preventDefault()
            submit.mutate(new FormData(event.currentTarget))
          }}
        >
          <h1 className="text-2xl font-semibold tracking-tight">{t('auth.signIn')}</h1>
          <Field label={t('common.email')} name="email" type="email" autoComplete="email" required />
          <Field label={t('common.password')} name="password" type="password" autoComplete="current-password" maxLength={128} required />
          <Button type="submit" className="w-full" disabled={submit.isPending}>
            {t('auth.signIn')}
          </Button>
        </form>
      </div>
    </main>
  )
}
