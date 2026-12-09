import { useTranslation } from "react-i18next";
import { useInfiniteQuery } from "@tanstack/react-query";
import { useNavigate, useParams, useSearchParams } from "react-router";
import { Button } from "@/components/ui/button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { canTest, isAdmin, useUser } from "@/features/auth/api";
import { PublishTokens } from "@/features/tokens/components/PublishTokens";
import { UpdateSettings } from "@/features/updates/components/UpdateSettings";
import type { VersionPage } from "@/features/versions/api";
import { UploadForm } from "@/features/versions/components/UploadForm";
import { VersionRow } from "@/features/versions/components/VersionRow";
import { api, errorMessage } from "@/shared/api";
import { FormDialog } from "@/shared/components/form";
import { useAction } from "@/shared/hooks/useAction";
import { usePackages } from "../api";
import { PackageForm } from "../components/PackageForm";
import { LogoForm, PackageLogo } from "../components/PackageLogo";

const versionsPageSize = 30;

export function PackagePage() {
  const { t } = useTranslation();
  const { packageId = "" } = useParams();
  const user = useUser();
  const [params, setParams] = useSearchParams();
  const requested = params.get("tab");
  const tab =
    isAdmin(user) && (requested === "tokens" || requested === "updates")
      ? requested
      : "versions";
  const navigate = useNavigate();
  const packages = usePackages();

  const versions = useInfiniteQuery({
    queryKey: ["versions", packageId],
    initialPageParam: "",
    queryFn: ({ pageParam }) =>
      api
        .get(`packages/${packageId}/versions`, {
          searchParams: { limit: versionsPageSize, before: pageParam },
        })
        .json<VersionPage>(),
    getNextPageParam: (last) => last.next,
  });
  const versionList = versions.data?.pages.flatMap((page) => page.items);

  const remove = useAction(async () => {
    await api.delete(`packages/${packageId}`);
    navigate("/");
  }, t("packages.deleted"));

  const current = packages.data?.find((p) => p.id === packageId);
  if (packages.isPending)
    return <p className="text-muted-foreground">{t("common.loading")}</p>;
  if (!current && packages.isError)
    return <p className="text-destructive">{errorMessage(packages.error)}</p>;
  if (!current) return <p>{t("packages.notFound")}</p>;

  return (
    <>
      <div className="flex flex-wrap items-center gap-2">
        <PackageLogo of={current} />
        <h1 className="mr-auto text-3xl font-semibold tracking-tight">
          {current.name}
        </h1>
        {canTest(user) && <UploadForm packageId={packageId} />}
        {isAdmin(user) && (
          <>
            <LogoForm packageId={packageId} />
            <PackageForm
              current={current}
              trigger={<Button variant="outline">{t("common.edit")}</Button>}
            />
            <FormDialog
              title={t("packages.confirmDelete", { name: current.name })}
              submitLabel={t("common.delete")}
              trigger={
                <Button variant="destructive">{t("common.delete")}</Button>
              }
              pending={remove.isPending}
              onSubmit={() => remove.mutateAsync(undefined)}
            />
          </>
        )}
      </div>
      <Tabs
        value={tab}
        onValueChange={(next) => setParams({ tab: next }, { replace: true })}
      >
        <TabsList>
          <TabsTrigger value="versions">{t("versions.title")}</TabsTrigger>
          {isAdmin(user) && (
            <TabsTrigger value="tokens">{t("tokens.title")}</TabsTrigger>
          )}
          {isAdmin(user) && (
            <TabsTrigger value="updates">{t("updates.title")}</TabsTrigger>
          )}
        </TabsList>
        <TabsContent value="versions">
          {versions.isPending && (
            <p className="py-6 text-muted-foreground">{t("common.loading")}</p>
          )}
          {versions.isError && (
            <p className="py-6 text-destructive">
              {errorMessage(versions.error)}
            </p>
          )}
          {versionList?.length === 0 && (
            <p className="py-6 text-muted-foreground">{t("versions.empty")}</p>
          )}
          {versionList?.map((v) => (
            <VersionRow key={v.id} version={v} />
          ))}
          {versions.hasNextPage && (
            <Button
              variant="outline"
              className="mt-6"
              disabled={versions.isFetchingNextPage}
              onClick={() => versions.fetchNextPage()}
            >
              {t("common.loadMore")}
            </Button>
          )}
        </TabsContent>
        {isAdmin(user) && (
          <TabsContent value="tokens" forceMount>
            <PublishTokens key={packageId} packageId={packageId} />
          </TabsContent>
        )}
        {isAdmin(user) && (
          <TabsContent value="updates" forceMount>
            <UpdateSettings key={packageId} of={current} />
          </TabsContent>
        )}
      </Tabs>
    </>
  );
}
