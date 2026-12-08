import { useTranslation } from 'react-i18next'
import { useQueryClient } from '@tanstack/react-query'
import { Link, Navigate, NavLink, Outlet, Route, Routes } from 'react-router'
import { Button } from '@/components/ui/button'
import { api, isAdmin } from './api'
import { useAction, useMe } from './hooks'
import { Brand, BrandTheme } from './components/Brand'
import { ThemeToggle } from './components/ThemeToggle'
import { NewUser } from './components/NewUser'
import { LanguageSelect } from './components/LanguageSelect'
import { AuthPage } from './pages/AuthPage'
import { CategoriesPage } from './pages/CategoriesPage'
import { PackagePage } from './pages/PackagePage'
import { PackagesPage } from './pages/PackagesPage'
import { SettingsPage } from './pages/SettingsPage'

function Layout() {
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

  const link = ({ isActive }: { isActive: boolean }) =>
    `flex items-center border-b-4 pt-1 ${isActive ? 'border-primary font-medium' : 'border-transparent text-muted-foreground hover:text-foreground'}`
  return (
    <>
      <header className="border-b-2 border-foreground">
        <div className="mx-auto flex max-w-5xl flex-wrap items-stretch gap-x-6 px-4">
          <Link to="/" className="flex items-center py-4 font-mono text-lg font-semibold">
            <Brand />
          </Link>
          <nav className="flex items-stretch gap-4 text-sm">
            <NavLink to="/" end className={link}>{t('nav.packages')}</NavLink>
            {isAdmin(me.data) && <NavLink to="/categories" className={link}>{t('nav.categories')}</NavLink>}
            {me.data.role === 'superadmin' && <NavLink to="/settings" className={link}>{t('nav.settings')}</NavLink>}
          </nav>
          <div className="ml-auto flex items-center gap-3 py-2 text-sm">
            {isAdmin(me.data) && <NewUser />}
            <span>
              {me.data.name} <span className="font-mono text-xs text-muted-foreground">[{me.data.role}]</span>
            </span>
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

export default function App() {
  return (
    <>
    <BrandTheme />
    <Routes>
      <Route path="/login" element={<AuthPage />} />
      <Route element={<Layout />}>
        <Route index element={<PackagesPage />} />
        <Route path="packages/:packageId" element={<PackagePage />} />
        <Route path="categories" element={<CategoriesPage />} />
        <Route path="settings" element={<SettingsPage />} />
      </Route>
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
    </>
  )
}
