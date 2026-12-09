import { useTranslation } from "react-i18next";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Textarea } from "@/components/ui/textarea";
import { Field, FormDialog } from "@/shared/components/form";
import { useAction } from "@/shared/hooks/useAction";
import { architectures, platforms, uploadVersion } from "../api";

export function UploadForm({ packageId }: { packageId: string }) {
  const { t } = useTranslation()
  const [percent, setPercent] = useState<number | null>(null);
  const upload = useAction((data: FormData) => {
    const file = data.get("file") as File;
    if (file.size > 500 * 1024 * 1024)
      throw new Error(t("versions.tooLarge"));
    const text = (name: string) => String(data.get(name) ?? "");
    setPercent(0);
    return uploadVersion(
      packageId,
      {
        tag: text("tag"),
        platform: text("platform"),
        arch: text("arch"),
        format: text("format"),
        changelog: text("changelog"),
      },
      file,
      setPercent,
    ).finally(() => setPercent(null));
  }, t("versions.uploaded"));

  return (
    <FormDialog
      title={t("versions.upload")}
      submitLabel={t("common.send")}
      trigger={<Button>{t("versions.upload")}</Button>}
      pending={upload.isPending}
      onSubmit={upload.mutateAsync}
    >
      <Field
        label="Tag"
        name="tag"
        placeholder="1.0.0"
        maxLength={50}
        required
      />
      <div className="space-y-2">
        <Label htmlFor="platform">{t("versions.platform")}</Label>
        <Select name="platform" required>
          <SelectTrigger id="platform" className="w-full">
            <SelectValue placeholder={t("common.choose")} />
          </SelectTrigger>
          <SelectContent>
            {Object.entries(platforms).map(([value, label]) => (
              <SelectItem key={value} value={value}>
                {label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
      <div className="space-y-2">
        <Label htmlFor="arch">{t("versions.arch")}</Label>
        <Select name="arch" defaultValue="universal">
          <SelectTrigger id="arch" className="w-full">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {architectures.map((value) => (
              <SelectItem key={value} value={value}>
                {value === "universal" ? t("versions.universal") : value}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
      <Field
        label={t("versions.format")}
        name="format"
        placeholder="deb"
        maxLength={16}
      />
      <div className="space-y-2">
        <Label htmlFor="changelog">Changelog</Label>
        <Textarea id="changelog" name="changelog" maxLength={10000} />
      </div>
      <Field label={t("versions.file")} name="file" type="file" required />
      {percent !== null && (
        <div className="space-y-1">
          <progress
            aria-label={t("versions.progress")}
            max={100}
            value={percent}
            className="h-2 w-full appearance-none bg-muted [&::-moz-progress-bar]:bg-primary [&::-webkit-progress-bar]:bg-muted [&::-webkit-progress-value]:bg-primary"
          />
          <p role="status" className="font-mono text-xs text-muted-foreground">
            {percent < 100 ? t("versions.uploading", { percent }) : t("versions.finishing")}
          </p>
        </div>
      )}
    </FormDialog>
  );
}
