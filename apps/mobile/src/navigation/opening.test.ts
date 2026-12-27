import { redirectSystemPath } from '@/app/+native-intent';
import { installFakeAppState } from '@/testing/fake-app-state';
import { phone, resetPhone } from '@/testing/fake-phone';

import { followOpening } from './opening';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const appState = installFakeAppState();
const link = 'tsynapse://agents';
const start = () => redirectSystemPath?.({ path: link, initial: true });

let leave: () => void;

beforeEach(() => {
  jest.useFakeTimers();
  resetPhone();
  leave = followOpening();
});
afterEach(() => leave());

test('the start after the app ended on a page that just opened is on the devices', () => {
  phone.processStartedAt += 1;
  expect(start()).toBe('/devices');
});

test('an interface that starts again in the same process follows the link', () => {
  expect(start()).toBe(link);
});

test('a page that stood for ten seconds is safe', () => {
  jest.advanceTimersByTime(9_999);
  phone.processStartedAt += 1;
  expect(start()).toBe('/devices');
  jest.advanceTimersByTime(1);
  expect(start()).toBe(link);
});

test('a page that was left for another app is safe', () => {
  appState.change('background');
  phone.processStartedAt += 1;
  expect(start()).toBe(link);
});
