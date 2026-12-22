import { requireNativeModule } from 'expo';

import { tsynapseNative as elsewhere } from './index.ts';
import { tsynapseNative } from './index.android.ts';

jest.mock('expo', () => {
  const android = {
    getHubUrl: jest.fn(() => 'http://hub.test:7420'),
    setHubUrl: jest.fn(),
    askForNotifications: jest.fn(),
    openNotificationSettings: jest.fn(() => true),
    takeOpenedMessage: jest.fn(() => ({ category: 'files' })),
    addListener: jest.fn(() => ({ remove: jest.fn() })),
  };
  return { requireNativeModule: () => android };
});

const android = requireNativeModule<Record<string, jest.Mock>>('TsynapseNative');

const called = (name: string) => android[name];

beforeEach(() => jest.clearAllMocks());

test('Android has everything and the other platforms have nothing', () => {
  expect(Object.values(tsynapseNative)).not.toContain(null);
  expect(Object.keys(elsewhere)).toEqual(Object.keys(tsynapseNative));
  expect(Object.values(elsewhere).every((feature) => feature === null)).toBe(true);
});

test('passes the hub address on', () => {
  expect(tsynapseNative.hubAddress?.get()).toBe('http://hub.test:7420');
  tsynapseNative.hubAddress?.set('http://other.test:7420');
  expect(called('setHubUrl')).toHaveBeenCalledWith('http://other.test:7420');
});

test.each([
  [{ granted: true, canAskAgain: true }, 0],
  [{ granted: false, canAskAgain: true }, 0],
  [{ granted: false, canAskAgain: false }, 1],
])('opens the settings only when Android does not ask any more: %j', async (answer, opened) => {
  called('askForNotifications')?.mockResolvedValue(answer);
  await tsynapseNative.services?.allowNotifications();
  expect(called('openNotificationSettings')).toHaveBeenCalledTimes(opened);
});

test('stops listening for opened messages', () => {
  const stop = tsynapseNative.push?.onOpened(() => undefined);
  const subscription = called('addListener')?.mock.results[0]?.value as { remove: jest.Mock };
  stop?.();
  expect(subscription.remove).toHaveBeenCalledTimes(1);
});
