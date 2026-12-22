/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import i18n from 'i18next'
import LanguageDetector from 'i18next-browser-languagedetector'
import { initReactI18next } from 'react-i18next'

import { convertDetectedLanguage } from './languages'

// Locale bundles are ~570-850KB each; importing all seven eagerly put
// ~4.6MB (gzip ~1.27MB) into the entry chunk. Load only the active
// language as its own async chunk, others on language switch.
type LocaleModule = { default: { translation: Record<string, string> } }

const localeLoaders: Record<string, () => Promise<LocaleModule>> = {
  en: () => import('./locales/en.json') as Promise<LocaleModule>,
  zhCN: () => import('./locales/zh.json') as Promise<LocaleModule>,
  fr: () => import('./locales/fr.json') as Promise<LocaleModule>,
  ru: () => import('./locales/ru.json') as Promise<LocaleModule>,
  ja: () => import('./locales/ja.json') as Promise<LocaleModule>,
  vi: () => import('./locales/vi.json') as Promise<LocaleModule>,
  zhTW: () => import('./locales/zh-TW.json') as Promise<LocaleModule>,
}

const loadedLanguages = new Set<string>()
const pendingLanguages = new Map<string, Promise<void>>()

export function loadLanguage(language: string): Promise<void> {
  const detected = convertDetectedLanguage(language)
  const code = detected.startsWith('zh')
    ? detected
    : detected.split('-')[0].toLowerCase()
  if (!localeLoaders[code]) return Promise.resolve()
  if (loadedLanguages.has(code)) return Promise.resolve()
  const pending = pendingLanguages.get(code)
  if (pending) return pending
  const task = localeLoaders[code]()
    .then((mod) => {
      i18n.addResourceBundle(
        code,
        'translation',
        mod.default.translation,
        true,
        true
      )
      loadedLanguages.add(code)
      // Bundle arrived after languageChanged fired; re-emit so already
      // mounted components re-render with the loaded translations
      // instead of staying on the English source keys.
      if ((i18n.resolvedLanguage || i18n.language) === code) {
        i18n.emit('languageChanged', code)
      }
    })
    .catch(() => {
      // Keys are English source text, so UI stays readable without a bundle.
    })
    .finally(() => {
      pendingLanguages.delete(code)
    })
  pendingLanguages.set(code, task)
  return task
}

void i18n
  .use(LanguageDetector)
  .use(initReactI18next)
  .init({
    resources: {},
    fallbackLng: 'zhCN',
    supportedLngs: ['en', 'zhCN', 'fr', 'ru', 'ja', 'vi', 'zhTW'],
    load: 'currentOnly',
    nsSeparator: false, // Allow literal colons in keys (e.g., URLs, labels)
    debug: import.meta.env.DEV,
    interpolation: {
      escapeValue: false, // not needed for react as it escapes by default
    },
    detection: {
      order: ['localStorage', 'navigator'],
      caches: ['localStorage'],
      // Browsers report `zh-CN`/`zh-TW`/`zh`; map them onto our `zhCN`/`zhTW`
      // codes (non-Chinese codes pass through for normal supportedLngs matching).
      convertDetectedLanguage,
    },
  })

i18n.on('languageChanged', (language) => {
  void loadLanguage(language)
})

/** Resolves once the initially detected language bundle is available. */
export const i18nReady: Promise<void> = loadLanguage(
  i18n.resolvedLanguage || i18n.language || 'en'
).then(() => {
  // Chinese fallback bundle loads in the background, off the first paint.
  if ((i18n.resolvedLanguage || i18n.language) !== 'zhCN') {
    void loadLanguage('zhCN')
  }
})

export default i18n
