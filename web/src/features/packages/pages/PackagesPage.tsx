import { useTranslation } from "react-i18next";
import { useState } from "react";
import { Link } from "react-router";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { isAdmin, useUser } from "@/features/auth/api";
import { useCategories } from "@/features/categories/api";
import { errorMessage } from "@/shared/api";
import { usePackages } from "../api";
import { PackageForm } from "../components/PackageForm";
import { PackageLogo } from "../components/PackageLogo";

export function PackagesPage() {
  const { t } = useTranslation();
  const user = useUser();
  const packages = usePackages();
  const categories = useCategories();
  const [search, setSearch] = useState("");

  const visible = packages.data?.filter((p) =>
    p.name.toLowerCase().includes(search.trim().toLowerCase()),
  );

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
              <li key={p.id} className="border-b">
                <Link
                  to={`/packages/${p.id}`}
                  className="group flex items-center gap-4 px-2 py-3 hover:bg-muted"
                >
                  {p.hasLogo ? (
                    <PackageLogo of={p} />
                  ) : (
                    <span
                      aria-hidden
                      className="grid size-10 place-items-center border font-mono text-lg uppercase"
                    >
                      {p.name.charAt(0)}
                    </span>
                  )}
                  <span className="mr-auto font-medium">{p.name}</span>
                  {p.latestTag && (
                    <span className="font-mono text-xs text-muted-foreground">
                      {p.latestTag}
                    </span>
                  )}
                  <span
                    aria-hidden
                    className="text-primary transition-transform group-hover:translate-x-1"
                  >
                    →
                  </span>
                </Link>
              </li>
            ))}
          </ul>
        </section>
      ))}
    </>
  );
}
