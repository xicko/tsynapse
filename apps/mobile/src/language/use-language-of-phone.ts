import { useLocales } from 'expo-localization';
import { useEffect, useState } from 'react';

import { reload } from '@/features/settings/reload';

import { chosenLanguage } from './language';

export function useLanguageOfPhone(): void {
  const locales = useLocales();
  const [atStart] = useState(chosenLanguage);
  useEffect(() => {
    if (chosenLanguage() !== atStart) reload();
  }, [atStart, locales]);
}
