import { getLocales } from 'expo-localization';
import { tsynapseNative } from 'tsynapse-native';

import { storage, storageKeys } from '@/storage/storage';

const languages = ['en', 'mn'] as const;
const choices = ['device', ...languages] as const;

export type Language = (typeof languages)[number];
export type LanguageChoice = (typeof choices)[number];

const atFirst: LanguageChoice = 'device';

const known = (code: string | null | undefined): Language | undefined =>
  languages.find((language) => language === code);

function savedChoice(): LanguageChoice {
  const saved = storage.getString(storageKeys.language);
  return choices.find((choice) => choice === saved) ?? atFirst;
}

function languageOnPhone() {
  const { language } = tsynapseNative;
  return language?.isSupported() ? language : null;
}

function tellPhone(choice: LanguageChoice): void {
  const phone = languageOnPhone();
  if (!phone) return;
  phone.choose(choice === 'device' ? null : choice);
  storage.set(storageKeys.phoneKnowsLanguage, true);
}

export function languageChoice(): LanguageChoice {
  const phone = languageOnPhone();
  const onPhone = known(phone?.chosen());
  const phoneKnows = phone && storage.getBoolean(storageKeys.phoneKnowsLanguage);
  return onPhone ?? (phoneKnows ? 'device' : savedChoice());
}

export function saveLanguage(choice: LanguageChoice): void {
  storage.set(storageKeys.language, choice);
  tellPhone(choice);
}

export function tellPhoneAtFirst(): void {
  if (!storage.getBoolean(storageKeys.phoneKnowsLanguage)) tellPhone(languageChoice());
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
