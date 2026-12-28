import { useTranslation } from 'react-i18next'
import { Link, Navigate, NavLink, Outlet } from 'react-router'
import { useMe } from '@/features/auth/api'
import { Brand } from '@/features/settings/components/Brand'
import { sections } from './sections'
import { UserMenu } from './UserMenu'

const navLink = ({ isActive }: { isActive: boolean }) =>
  `flex items-center border-b-4 pt-1 ${isActive ? 'border-primary font-medium' : 'border-transparent text-muted-foreground hover:text-foreground'}`

export function Layout() {
  const { t } = useTranslation()
  const me = useMe()

  if (me.isPending) return <p className="p-8 text-muted-foreground">{t('common.loading')}</p>
  if (me.isError) return <p className="p-8">{t('nav.apiUnreachable')}</p>
  if (!me.data) return <Navigate to="/login" replace />
  const user = me.data

  return (
    <>
      <header className="border-b-2 border-foreground">
        <div className="mx-auto flex max-w-5xl flex-wrap items-stretch gap-x-6 px-4">
          <Link to="/" className="flex items-center py-4 font-mono text-lg font-semibold">
            <Brand />
          </Link>
          <nav className="flex items-stretch gap-4 text-sm">
            <NavLink to="/" end className={navLink}>{t('nav.packages')}</NavLink>
            {sections
              .filter(({ allowed }) => allowed(user))
              .map(({ path, label }) => (
                <NavLink key={path} to={`/${path}`} className={navLink}>{t(label)}</NavLink>
              ))}
          </nav>
          <div className="ml-auto flex min-w-0 items-center py-2 text-sm">
            <UserMenu user={me.data} />
          </div>
        </div>
      </header>
      <main className="mx-auto max-w-5xl space-y-6 px-4 py-10">
        <Outlet context={me.data} />
      </main>
    </>
  )
}
