import { useTranslation } from "react-i18next";
import { useNavigate, useParams, useSearchParams } from "react-router";
import { Button } from "@/components/ui/button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { canTest, isAdmin, useUser } from "@/features/auth/api";
import { PublishKeys } from "@/features/publishkeys/components/PublishKeys";
import { UpdateSettings } from "@/features/updates/components/UpdateSettings";
import { useVersions } from "@/features/versions/api";
import { Highlights } from "@/features/versions/components/Highlights";
import { UploadForm } from "@/features/versions/components/UploadForm";
import { VersionRow } from "@/features/versions/components/VersionRow";
import { errorMessage } from "@/shared/api";
import { Logo } from "@/shared/components/Logo";
import { FormDialog } from "@/shared/components/form";
import { useAction } from "@/shared/hooks/useAction";
import { deletePackage, logoUrl, usePackages } from "../api";
import { PackageForm } from "../components/PackageForm";
import { LogoForm } from "../components/PackageLogo";

export function PackagePage() {
  const { t } = useTranslation();
  const { packageId = "" } = useParams();
  const user = useUser();
  const [params, setParams] = useSearchParams();
  const requested = params.get("tab");
  const tab =
    isAdmin(user) && (requested === "keys" || requested === "updates")
      ? requested
      : requested === "versions"
        ? "versions"
        : "main";
  const navigate = useNavigate();
  const packages = usePackages();

  const versions = useVersions(packageId);

  const remove = useAction(async () => {
    await deletePackage(packageId);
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
        {current.hasLogo && <Logo src={logoUrl(current)} name={current.name} />}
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
      {current.description && (
        <p className="whitespace-pre-wrap text-muted-foreground">{current.description}</p>
      )}
      <Tabs
        value={tab}
        onValueChange={(next) => setParams({ tab: next }, { replace: true })}
      >
        <TabsList>
          <TabsTrigger value="main">{t("versions.main")}</TabsTrigger>
          <TabsTrigger value="versions">{t("versions.title")}</TabsTrigger>
          {isAdmin(user) && (
            <TabsTrigger value="keys">{t("publishKeys.title")}</TabsTrigger>
          )}
          {isAdmin(user) && (
            <TabsTrigger value="updates">{t("updates.title")}</TabsTrigger>
          )}
        </TabsList>
        <TabsContent value="main">
          <Highlights packageId={packageId} />
        </TabsContent>
        <TabsContent value="versions">
          {versions.isPending && (
            <p className="py-6 text-muted-foreground">{t("common.loading")}</p>
          )}
          {versions.isError && (
            <p className="py-6 text-destructive">
              {errorMessage(versions.error)}
            </p>
          )}
          {versions.data?.length === 0 && (
            <p className="py-6 text-muted-foreground">{t("versions.empty")}</p>
          )}
          {versions.data?.map((v) => (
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
          <TabsContent value="keys" forceMount>
            <PublishKeys key={packageId} packageId={packageId} />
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
