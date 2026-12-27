import { getLocales } from 'expo-localization';

import { chosenLanguage, languageChoice, saveLanguage } from './language';

jest.mock('expo-localization', () => ({ getLocales: jest.fn() }));

function deviceSpeaks(...codes: string[]) {
  jest.mocked(getLocales).mockReturnValue(codes.map((languageCode) => ({ languageCode })) as never);
}

test('the app follows the device until somebody chooses', () => {
  deviceSpeaks('mn');
  expect([languageChoice(), chosenLanguage()]).toEqual(['device', 'mn']);
});

test('the first language of the device that the app knows counts', () => {
  deviceSpeaks('de', 'mn', 'en');
  expect(chosenLanguage()).toBe('mn');
});

test('a device in another language gets English', () => {
  deviceSpeaks('de');
  expect(chosenLanguage()).toBe('en');
});

test('a choice counts more than the device, until the device decides again', () => {
  deviceSpeaks('mn');
  saveLanguage('en');
  expect([languageChoice(), chosenLanguage()]).toEqual(['en', 'en']);
  saveLanguage('device');
  expect([languageChoice(), chosenLanguage()]).toEqual(['device', 'mn']);
});
