import { Button } from '@/components/ui/button'
import { useThemeSwitch } from '@/shared/hooks/useThemeSwitch'

export function ThemeToggle() {
  const { label, Icon, toggle } = useThemeSwitch()
  return (
    <Button variant="ghost" size="icon" aria-label={label} onClick={toggle}>
      <Icon />
    </Button>
  )
}
