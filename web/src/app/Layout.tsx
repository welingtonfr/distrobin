import { useQueryClient } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { Link, Navigate, NavLink, Outlet } from 'react-router'
import { Button } from '@/components/ui/button'
import { isAdmin, useMe } from '@/features/auth/api'
import { Brand } from '@/features/settings/components/Brand'
import { ChangePassword } from '@/features/users/components/ChangePassword'
import { api } from '@/shared/api'
import { LanguageSelect } from '@/shared/components/LanguageSelect'
import { ThemeToggle } from '@/shared/components/ThemeToggle'
import { useAction } from '@/shared/hooks/useAction'

const navLink = ({ isActive }: { isActive: boolean }) =>
  `flex items-center border-b-4 pt-1 ${isActive ? 'border-primary font-medium' : 'border-transparent text-muted-foreground hover:text-foreground'}`

export function Layout() {
  const { t } = useTranslation()
  const me = useMe()
  const client = useQueryClient()
  const logout = useAction(async () => {
    await api.post('auth/logout')
    client.clear()
  }, t('nav.signedOut'))

  if (me.isPending) return <p className="p-8 text-muted-foreground">{t('common.loading')}</p>
  if (me.isError) return <p className="p-8">{t('nav.apiUnreachable')}</p>
  if (!me.data) return <Navigate to="/login" replace />

  return (
    <>
      <header className="border-b-2 border-foreground">
        <div className="mx-auto flex max-w-5xl flex-wrap items-stretch gap-x-6 px-4">
          <Link to="/" className="flex items-center py-4 font-mono text-lg font-semibold">
            <Brand />
          </Link>
          <nav className="flex items-stretch gap-4 text-sm">
            <NavLink to="/" end className={navLink}>{t('nav.packages')}</NavLink>
            {isAdmin(me.data) && <NavLink to="/categories" className={navLink}>{t('nav.categories')}</NavLink>}
            {isAdmin(me.data) && <NavLink to="/users" className={navLink}>{t('nav.users')}</NavLink>}
            {me.data.role === 'superadmin' && <NavLink to="/settings" className={navLink}>{t('nav.settings')}</NavLink>}
          </nav>
          <div className="ml-auto flex min-w-0 flex-wrap items-center justify-end gap-x-3 gap-y-2 py-2 text-sm">
            <span className="max-w-full truncate">
              {me.data.name} <span className="font-mono text-xs text-muted-foreground">[{me.data.role}]</span>
            </span>
            <ChangePassword />
            <LanguageSelect />
            <ThemeToggle />
            <Button variant="ghost" size="sm" onClick={() => logout.mutate(undefined)}>{t('nav.signOut')}</Button>
          </div>
        </div>
      </header>
      <main className="mx-auto max-w-5xl space-y-6 px-4 py-10">
        <Outlet context={me.data} />
      </main>
    </>
  )
}
