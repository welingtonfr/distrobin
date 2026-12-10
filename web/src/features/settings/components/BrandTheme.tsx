import { useEffect } from "react";
import { brandLogoUrl, defaultBrandName, useSettings } from "../api";

const defaultIcon = "/favicon.svg";

function textOn(hex: string) {
  const [r, g, b] = [1, 3, 5].map((i) => {
    const c = parseInt(hex.slice(i, i + 2), 16) / 255;
    return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b > 0.179 ? "#000000" : "#ffffff";
}

export function BrandTheme() {
  const settings = useSettings().data;
  useEffect(() => {
    document.title = settings?.name || defaultBrandName;
    const icon = document.querySelector<HTMLLinkElement>('link[rel="icon"]');
    if (icon) {
      icon.href = settings?.hasLogo ? brandLogoUrl(settings) : defaultIcon;
      if (settings?.hasLogo) icon.removeAttribute("type");
      else icon.type = "image/svg+xml";
    }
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
