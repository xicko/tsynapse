import { getLocales } from 'expo-localization';

import { storage, storageKeys } from '@/storage/storage';

const languages = ['en', 'mn'] as const;
const choices = ['device', ...languages] as const;

export type Language = (typeof languages)[number];
export type LanguageChoice = (typeof choices)[number];

const atFirst: LanguageChoice = 'en';

const known = (code: string | null | undefined): Language | undefined =>
  languages.find((language) => language === code);

export function languageChoice(): LanguageChoice {
  const saved = storage.getString(storageKeys.language);
  return choices.find((choice) => choice === saved) ?? atFirst;
}

export function saveLanguage(choice: LanguageChoice): void {
  storage.set(storageKeys.language, choice);
}

function languageOfDevice(): Language | undefined {
  return getLocales()
    .map(({ languageCode }) => known(languageCode))
    .find((language) => language !== undefined);
}

export function chosenLanguage(): Language {
  const choice = languageChoice();
  return choice === 'device' ? (languageOfDevice() ?? 'en') : choice;
}
