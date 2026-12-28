import { Navigate, Route, Routes } from 'react-router'
import { CatalogPackagePage } from '@/features/catalog/pages/CatalogPackagePage'
import { CatalogPage } from '@/features/catalog/pages/CatalogPage'
import { AuthPage } from '@/features/auth/pages/AuthPage'
import { PackagePage } from '@/features/packages/pages/PackagePage'
import { PackagesPage } from '@/features/packages/pages/PackagesPage'
import { BrandTheme } from '@/features/settings/components/BrandTheme'
import { Allowed } from './Allowed'
import { EmbedLayout } from './EmbedLayout'
import { Layout } from './Layout'
import { sections } from './sections'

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
          {sections.map(({ path, allowed, Page }) => (
            <Route
              key={path}
              path={path}
              element={
                <Allowed allowed={allowed}>
                  <Page />
                </Allowed>
              }
            />
          ))}
        </Route>
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </>
  )
}
