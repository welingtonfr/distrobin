import { useTranslation } from 'react-i18next'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { changeLanguage, locales, type Language } from '../i18n'

export function LanguageSelect() {
  const { t, i18n } = useTranslation()

  return (
    <Select value={i18n.language} onValueChange={(value) => changeLanguage(value as Language)}>
      <SelectTrigger size="sm" aria-label={t('common.language')}>
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        {Object.entries(locales).map(([language, locale]) => (
          <SelectItem key={language} value={language}>{locale.languageName}</SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}
