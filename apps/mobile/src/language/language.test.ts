import { getLocales } from 'expo-localization';

import { chosenLanguage, languageChoice, saveLanguage } from './language';

jest.mock('expo-localization', () => ({ getLocales: jest.fn() }));

function deviceSpeaks(...codes: string[]) {
  jest.mocked(getLocales).mockReturnValue(codes.map((languageCode) => ({ languageCode })) as never);
}

test('the app is English until somebody chooses, also on a device in Mongolian', () => {
  deviceSpeaks('mn');
  expect([languageChoice(), chosenLanguage()]).toEqual(['en', 'en']);
});

test('a choice counts more than the device, until the device decides', () => {
  deviceSpeaks('en');
  saveLanguage('mn');
  expect([languageChoice(), chosenLanguage()]).toEqual(['mn', 'mn']);
  saveLanguage('device');
  expect([languageChoice(), chosenLanguage()]).toEqual(['device', 'en']);
});

test('the first language of the device that the app knows counts, or else English', () => {
  saveLanguage('device');
  deviceSpeaks('de', 'mn', 'en');
  expect(chosenLanguage()).toBe('mn');
  deviceSpeaks('de');
  expect(chosenLanguage()).toBe('en');
});
