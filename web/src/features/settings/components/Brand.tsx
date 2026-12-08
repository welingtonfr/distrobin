import { useEffect } from "react";
import { useSettings } from '../api'

const defaultName = "distrobin";

export function Brand({ large = false }: { large?: boolean }) {
  const settings = useSettings().data;
  const name = settings?.name || defaultName;
  if (settings?.hasLogo) {
    return (
      <img
        src={`/api/settings/logo?v=${encodeURIComponent(settings.updatedAt)}`}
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

function textOn(hex: string) {
  const [r, g, b] = [1, 3, 5].map((i) => {
    const c = parseInt(hex.slice(i, i + 2), 16) / 255;
    return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b > 0.179 ? "#000000" : "#ffffff";
}

/** Aplica nome e cor configurados. Sem configuração, valem o título e o tema do CSS. */
export function BrandTheme() {
  const settings = useSettings().data;
  useEffect(() => {
    document.title = settings?.name || defaultName;
    const { style } = document.documentElement;
    const color = settings?.color;
    const values = {
      "--primary": color,
      "--ring": color,
      "--primary-foreground": color && textOn(color),
    };
    for (const [property, value] of Object.entries(values)) {
      if (value) style.setProperty(property, value);
      else style.removeProperty(property);
    }
  }, [settings]);
  return null;
}
