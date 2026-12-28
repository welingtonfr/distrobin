import { useTranslation } from "react-i18next";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { isAdmin, useUser } from "@/features/auth/api";
import { useCategories } from "@/features/categories/api";
import { errorMessage } from "@/shared/api";
import { PackageRow } from "@/shared/components/PackageRow";
import { matching } from "@/shared/search";
import { logoUrl, usePackages } from "../api";
import { PackageForm } from "../components/PackageForm";

export function PackagesPage() {
  const { t } = useTranslation();
  const user = useUser();
  const packages = usePackages();
  const categories = useCategories();
  const [search, setSearch] = useState("");

  const visible = packages.data && matching(packages.data, search);

  const sections =
    categories.data &&
    [...categories.data, { id: null, name: t("packages.uncategorized") }]
      .map(({ id, name }) => ({
        id: id ?? "uncategorized",
        name,
        items: visible?.filter((p) => p.categoryId === id) ?? [],
      }))
      .filter((section) => section.items.length > 0);

  return (
    <>
      <div className="flex flex-wrap items-center gap-2">
        <h1 className="mr-auto text-3xl font-semibold tracking-tight">
          {t("packages.title")}
        </h1>
        <Input
          type="search"
          aria-label={t("packages.search")}
          placeholder={t("packages.searchPlaceholder")}
          className="w-56"
          value={search}
          onChange={(event) => setSearch(event.target.value)}
        />
        {isAdmin(user) && (
          <PackageForm trigger={<Button>{t("packages.new")}</Button>} />
        )}
      </div>
      {(packages.isPending || categories.isPending) && (
        <p className="text-muted-foreground">{t("common.loading")}</p>
      )}
      {(packages.error || categories.error) && (
        <p className="text-destructive">
          {errorMessage(packages.error ?? categories.error)}
        </p>
      )}
      {visible?.length === 0 && (
        <p className="text-muted-foreground">{t("packages.noneFound")}</p>
      )}
      {sections?.map(({ id, name, items }) => (
        <section key={id} aria-labelledby={id} className="pt-4">
          <h2
            id={id}
            className="flex items-baseline justify-between border-b-2 border-foreground pb-2 font-mono text-sm font-semibold tracking-widest uppercase"
          >
            {name}
            <span className="text-xs font-normal tracking-normal text-muted-foreground">
              {t("packages.count", { count: items.length })}
            </span>
          </h2>
          <ul>
            {items.map((p) => (
              <PackageRow
                key={p.id}
                to={`/packages/${p.id}`}
                name={p.name}
                logo={p.hasLogo ? logoUrl(p) : undefined}
                tag={p.latestTag}
              />
            ))}
          </ul>
        </section>
      ))}
    </>
  );
}
