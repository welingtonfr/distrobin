import { useTranslation } from 'react-i18next'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { changeLanguage, locales, type Language } from '@/i18n'

export function LanguageSelect() {
  const { t, i18n } = useTranslation()

  return (
    <Select value={i18n.language} onValueChange={(value) => changeLanguage(value as Language)}>
      <SelectTrigger size="sm" aria-label={t('common.language')}>
        <SelectValue>
          <span className="uppercase sm:hidden">{i18n.language.split('-')[0]}</span>
          <span className="hidden sm:inline">{locales[i18n.language as Language].languageName}</span>
        </SelectValue>
      </SelectTrigger>
      <SelectContent>
        {Object.entries(locales).map(([language, locale]) => (
          <SelectItem key={language} value={language}>{locale.languageName}</SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}
