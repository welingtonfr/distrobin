import i18n from 'i18next'
import { initReactI18next } from 'react-i18next'
import { embedLanguage } from '@/shared/embed'
import { en } from './locales/en'
import { ptBR } from './locales/pt-BR'

export const locales = { en, 'pt-BR': ptBR }
export type Language = keyof typeof locales

const languages = Object.keys(locales) as Language[]
const storageKey = 'language'

const baseOf = (tag: string) => tag.split('-')[0].toLowerCase()

function initialLanguage(): Language {
  const preferred = [embedLanguage, localStorage.getItem(storageKey), ...navigator.languages]
  for (const tag of preferred) {
    const match = tag && languages.find((language) => baseOf(language) === baseOf(tag))
    if (match) return match
  }
  return 'en'
}

i18n.on('languageChanged', (language) => {
  document.documentElement.lang = language
})

void i18n.use(initReactI18next).init({
  lng: initialLanguage(),
  fallbackLng: 'en',
  resources: Object.fromEntries(languages.map((language) => [language, { translation: locales[language] }])),
  interpolation: { escapeValue: false },
})

export function changeLanguage(language: Language) {
  localStorage.setItem(storageKey, language)
  return i18n.changeLanguage(language)
}

export default i18n
