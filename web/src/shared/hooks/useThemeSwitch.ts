import { MoonIcon, SunIcon } from 'lucide-react'
import { useTheme } from 'next-themes'
import { useTranslation } from 'react-i18next'

export function useThemeSwitch() {
  const { t } = useTranslation()
  const { resolvedTheme, setTheme } = useTheme()
  const dark = resolvedTheme === 'dark'
  return {
    label: dark ? t('theme.light') : t('theme.dark'),
    Icon: dark ? SunIcon : MoonIcon,
    toggle: () => setTheme(dark ? 'light' : 'dark'),
  }
}
