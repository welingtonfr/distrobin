import { Navigate, Route, Routes } from 'react-router'
import { CatalogPackagePage } from '@/features/catalog/pages/CatalogPackagePage'
import { CatalogPage } from '@/features/catalog/pages/CatalogPage'
import { AuthPage } from '@/features/auth/pages/AuthPage'
import { CategoriesPage } from '@/features/categories/pages/CategoriesPage'
import { PackagePage } from '@/features/packages/pages/PackagePage'
import { PackagesPage } from '@/features/packages/pages/PackagesPage'
import { BrandTheme } from '@/features/settings/components/BrandTheme'
import { SettingsPage } from '@/features/settings/pages/SettingsPage'
import { UsersPage } from '@/features/users/pages/UsersPage'
import { EmbedLayout } from './EmbedLayout'
import { Layout } from './Layout'

export default function App() {
  return (
    <>
      <BrandTheme />
      <Routes>
        <Route path="/login" element={<AuthPage />} />
        <Route path="/embed" element={<EmbedLayout />}>
          <Route index element={<CatalogPage />} />
          <Route path="packages/:packageId" element={<CatalogPackagePage />} />
        </Route>
        <Route element={<Layout />}>
          <Route index element={<PackagesPage />} />
          <Route path="packages/:packageId" element={<PackagePage />} />
          <Route path="categories" element={<CategoriesPage />} />
          <Route path="settings" element={<SettingsPage />} />
          <Route path="users" element={<UsersPage />} />
        </Route>
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </>
  )
}
