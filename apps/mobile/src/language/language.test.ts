import { getLocales } from 'expo-localization';

import { phone, resetPhone } from '@/testing/fake-phone';

import { chosenLanguage, languageChoice, saveLanguage, tellPhoneAtFirst } from './language';

jest.mock('expo-localization', () => ({ getLocales: jest.fn() }));
jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

beforeEach(resetPhone);

function deviceSpeaks(...codes: string[]) {
  jest.mocked(getLocales).mockReturnValue(codes.map((languageCode) => ({ languageCode })) as never);
}

test.each([
  ['mn', 'mn'],
  ['en', 'en'],
  ['de', 'en'],
])('until somebody chooses, a device in "%s" starts the app in "%s"', (device, language) => {
  deviceSpeaks(device);
  expect([languageChoice(), chosenLanguage()]).toEqual(['device', language]);
});

test('a choice counts more than the device, until the device decides', () => {
  deviceSpeaks('en');
  saveLanguage('mn');
  expect([languageChoice(), chosenLanguage()]).toEqual(['mn', 'mn']);
  deviceSpeaks('mn');
  saveLanguage('en');
  expect([languageChoice(), chosenLanguage()]).toEqual(['en', 'en']);
  deviceSpeaks('en');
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

describe('on a phone that keeps a language for each app', () => {
  beforeEach(() => {
    phone.hasLanguages = true;
    deviceSpeaks('mn');
  });

  test('the app begins in the language of the phone and leaves the choice there open', () => {
    tellPhoneAtFirst();
    expect([phone.language, languageChoice(), chosenLanguage()]).toEqual([null, 'device', 'mn']);
  });

  test('a language chosen in the settings of the phone before the first start stays', () => {
    phone.language = 'mn';
    tellPhoneAtFirst();
    expect([phone.language, languageChoice()]).toEqual(['mn', 'mn']);
  });

  test('a choice from before the phone kept it stays', () => {
    phone.hasLanguages = false;
    saveLanguage('mn');
    phone.hasLanguages = true;
    tellPhoneAtFirst();
    expect([phone.language, languageChoice()]).toEqual(['mn', 'mn']);
  });

  test('the phone hears of a choice in the app', () => {
    saveLanguage('mn');
    expect(phone.language).toBe('mn');
    saveLanguage('device');
    expect([phone.language, languageChoice()]).toEqual([null, 'device']);
  });

  test('what the settings of the phone say later counts, also at the next start', () => {
    saveLanguage('mn');
    phone.language = null;
    tellPhoneAtFirst();
    expect([phone.language, languageChoice()]).toEqual([null, 'device']);
  });
});
