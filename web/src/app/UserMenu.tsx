import { useQueryClient } from '@tanstack/react-query'
import { ChevronDownIcon, KeyRoundIcon, LogOutIcon, MoonIcon, SunIcon } from 'lucide-react'
import { useTheme } from 'next-themes'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import type { User } from '@/features/auth/api'
import { ChangePassword } from '@/features/users/components/ChangePassword'
import { changeLanguage, locales, type Language } from '@/i18n'
import { api } from '@/shared/api'
import { useAction } from '@/shared/hooks/useAction'

export function UserMenu({ user }: { user: User }) {
  const { t, i18n } = useTranslation()
  const { resolvedTheme, setTheme } = useTheme()
  const client = useQueryClient()
  const [passwordOpen, setPasswordOpen] = useState(false)
  const dark = resolvedTheme === 'dark'
  const logout = useAction(async () => {
    await api.post('auth/logout')
    client.clear()
  }, t('nav.signedOut'))

  return (
    <>
      <DropdownMenu modal={false}>
        <DropdownMenuTrigger asChild>
          <Button variant="ghost" size="sm" className="max-w-full gap-2" aria-label={t('nav.account')}>
            <span className="truncate">{user.name}</span>
            <span className="font-mono text-xs text-muted-foreground">[{user.role}]</span>
            <ChevronDownIcon />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" className="min-w-56">
          <DropdownMenuLabel className="space-y-0.5">
            <p className="truncate text-sm font-medium text-foreground">{user.name}</p>
            <p className="truncate">{user.email}</p>
          </DropdownMenuLabel>
          <DropdownMenuSeparator />
          <DropdownMenuItem onSelect={() => setPasswordOpen(true)}>
            <KeyRoundIcon />
            {t('users.changePassword')}
          </DropdownMenuItem>
          <DropdownMenuItem onSelect={() => setTheme(dark ? 'light' : 'dark')}>
            {dark ? <SunIcon /> : <MoonIcon />}
            {dark ? t('theme.light') : t('theme.dark')}
          </DropdownMenuItem>
          <DropdownMenuSeparator />
          <DropdownMenuLabel>{t('common.language')}</DropdownMenuLabel>
          <DropdownMenuRadioGroup value={i18n.language} onValueChange={(value) => changeLanguage(value as Language)}>
            {Object.entries(locales).map(([language, locale]) => (
              <DropdownMenuRadioItem key={language} value={language}>
                {locale.languageName}
              </DropdownMenuRadioItem>
            ))}
          </DropdownMenuRadioGroup>
          <DropdownMenuSeparator />
          <DropdownMenuItem onSelect={() => logout.mutate(undefined)}>
            <LogOutIcon />
            {t('nav.signOut')}
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
      <ChangePassword open={passwordOpen} onOpenChange={setPasswordOpen} />
    </>
  )
}
