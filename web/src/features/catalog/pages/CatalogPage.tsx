import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Input } from '@/components/ui/input'
import { errorMessage } from '@/shared/api'
import { PackageRow } from '@/shared/components/PackageRow'
import { matching } from '@/shared/search'
import { publicLogoUrl, usePublicPackages, type PublicPackage } from '../api'

function byCategory(packages: PublicPackage[]) {
  const sections = new Map<string, PublicPackage[]>()
  for (const p of packages) sections.set(p.category, [...(sections.get(p.category) ?? []), p])
  return [...sections]
}

export function CatalogPage() {
  const { t } = useTranslation()
  const packages = usePublicPackages()
  const [search, setSearch] = useState('')

  if (packages.isPending) return <p className="text-muted-foreground">{t('common.loading')}</p>
  if (packages.isError) return <p className="text-destructive">{errorMessage(packages.error)}</p>

  const visible = matching(packages.data, search)

  return (
    <>
      <Input
        type="search"
        aria-label={t('packages.search')}
        placeholder={t('packages.searchPlaceholder')}
        value={search}
        onChange={(event) => setSearch(event.target.value)}
      />
      {visible.length === 0 && <p className="pt-4 text-muted-foreground">{t('packages.noneFound')}</p>}
      {byCategory(visible).map(([category, items]) => (
        <section key={category} className="pt-6">
          <h2 className="border-b-2 border-foreground pb-2 font-mono text-sm font-semibold tracking-widest uppercase">
            {category || t('packages.uncategorized')}
          </h2>
          <ul>
            {items.map((p) => (
              <PackageRow
                key={p.id}
                to={`/embed/packages/${p.id}`}
                name={p.name}
                logo={p.hasLogo ? publicLogoUrl(p) : undefined}
                tag={p.latestTag}
              />
            ))}
          </ul>
        </section>
      ))}
    </>
  )
}
