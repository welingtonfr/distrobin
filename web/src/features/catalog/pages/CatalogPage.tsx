import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { Input } from '@/components/ui/input'
import { errorMessage } from '@/shared/api'
import { usePublicPackages, type PublicPackage } from '../api'
import { Logo } from '../components/Logo'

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

  const visible = packages.data.filter((p) => p.name.toLowerCase().includes(search.trim().toLowerCase()))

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
              <li key={p.id} className="border-b">
                <Link to={`/embed/packages/${p.id}`} className="group flex items-center gap-4 px-2 py-3 hover:bg-muted">
                  <Logo of={p} />
                  <span className="mr-auto font-medium">{p.name}</span>
                  <span className="font-mono text-xs text-muted-foreground">{p.latestTag}</span>
                  <span aria-hidden className="text-primary transition-transform group-hover:translate-x-1">
                    →
                  </span>
                </Link>
              </li>
            ))}
          </ul>
        </section>
      ))}
    </>
  )
}
