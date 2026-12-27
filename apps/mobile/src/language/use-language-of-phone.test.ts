import { renderHook } from '@testing-library/react-native';
import { getLocales, useLocales } from 'expo-localization';

import { reload } from '@/features/settings/reload';

import { saveLanguage } from './language';
import { useLanguageOfPhone } from './use-language-of-phone';

jest.mock('expo-localization', () => ({ getLocales: jest.fn(), useLocales: jest.fn() }));
jest.mock('@/features/settings/reload', () => ({ reload: jest.fn() }));

function phoneSpeaks(...codes: string[]) {
  const locales = codes.map((languageCode) => ({ languageCode })) as never;
  jest.mocked(getLocales).mockReturnValue(locales);
  jest.mocked(useLocales).mockReturnValue(locales);
}

test('the interface starts again when another language counts, not at every change', () => {
  saveLanguage('device');
  phoneSpeaks('en');
  const { rerender } = renderHook(useLanguageOfPhone);
  phoneSpeaks('de', 'en');
  rerender({});
  expect(reload).not.toHaveBeenCalled();
  phoneSpeaks('mn');
  rerender({});
  expect(reload).toHaveBeenCalledTimes(1);
});
