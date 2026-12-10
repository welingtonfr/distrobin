import { brandLogoUrl, defaultBrandName, useSettings } from "../api";

export function Brand({ large = false }: { large?: boolean }) {
  const settings = useSettings().data;
  const name = settings?.name || defaultBrandName;
  if (settings?.hasLogo) {
    return (
      <img
        src={brandLogoUrl(settings)}
        alt={name}
        className={
          large
            ? "max-h-24 max-w-full self-start object-contain"
            : "max-h-8 max-w-48 object-contain"
        }
      />
    );
  }
  return (
    <span className="flex items-center gap-[0.4em]">
      <span
        aria-hidden
        className="grid size-[1.3em] shrink-0 place-items-center bg-primary leading-none text-primary-foreground"
      >
        {name.charAt(0).toLowerCase()}
      </span>
      <span>
        {name}
        <span className="text-primary">/</span>
      </span>
    </span>
  );
}
