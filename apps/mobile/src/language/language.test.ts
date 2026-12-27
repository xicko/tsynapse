import { getLocales } from 'expo-localization';

import { phone, resetPhone } from '@/testing/fake-phone';

import { chosenLanguage, languageChoice, saveLanguage, tellPhoneAtFirst } from './language';

jest.mock('expo-localization', () => ({ getLocales: jest.fn() }));
jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

beforeEach(resetPhone);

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

describe('on a phone that keeps a language for each app', () => {
  beforeEach(() => {
    phone.hasLanguages = true;
    deviceSpeaks('mn');
  });

  test('the phone hears that the app begins in English', () => {
    tellPhoneAtFirst();
    expect([phone.language, languageChoice()]).toEqual(['en', 'en']);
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
