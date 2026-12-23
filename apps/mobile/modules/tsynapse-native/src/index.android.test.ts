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
    readWirelessAdb: jest.fn(() => Promise.resolve(null)),
    askRootAboutAdb: jest.fn(() => Promise.resolve('look')),
    verifyAdbPort: jest.fn((port: number) => Promise.resolve(`verify ${port}`)),
    openAdbPort: jest.fn((port: number) => Promise.resolve(`open ${port}`)),
    closeAdbPort: jest.fn(() => Promise.resolve('close')),
    keepAdbPort: jest.fn((port: number) => Promise.resolve(`keep ${port}`)),
    forgetAdbPort: jest.fn(() => Promise.resolve('forget')),
    canAddWidgets: jest.fn(() => true),
    addWidget: jest.fn((kind: string) => kind === 'devices'),
    addListener: jest.fn(() => ({ remove: jest.fn() })),
    pick: jest.fn(() => Promise.resolve([])),
    copy: jest.fn(() => Promise.resolve()),
    giveBack: jest.fn(),
    giveBackAllBut: jest.fn(),
    OpenDocument: jest.fn(),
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

test('each root request reaches its own function of the phone', async () => {
  const { wirelessAdb } = tsynapseNative;
  expect(await wirelessAdb?.readState()).toBeNull();
  expect(await wirelessAdb?.askRoot()).toBe('look');
  expect(await wirelessAdb?.verify(5556)).toBe('verify 5556');
  expect(await wirelessAdb?.open(5556)).toBe('open 5556');
  expect(await wirelessAdb?.close()).toBe('close');
  expect(await wirelessAdb?.keepAfterRestart(5556)).toBe('keep 5556');
  expect(await wirelessAdb?.forgetAfterRestart()).toBe('forget');
});

test('a widget is asked for by its kind', () => {
  expect(tsynapseNative.widgets?.canAdd()).toBe(true);
  expect(tsynapseNative.widgets?.add('devices')).toBe(true);
  expect(called('addWidget')).toHaveBeenCalledWith('devices');
});

test('each request about a chosen file reaches its own function of the phone', async () => {
  const { documents } = tsynapseNative;
  const uri = 'content://provider.test/document/1';
  expect(await documents?.pick(true)).toEqual([]);
  expect(called('pick')).toHaveBeenCalledWith(true);
  documents?.open({ uri, sizeBytes: 5, modifiedAt: null });
  expect(called('OpenDocument')).toHaveBeenCalledWith(uri, 5, null);
  await documents?.copy(uri, 'file:///copy');
  expect(called('copy')).toHaveBeenCalledWith(uri, 'file:///copy');
  documents?.giveBack(uri);
  expect(called('giveBack')).toHaveBeenCalledWith(uri);
  documents?.giveBackAllBut([uri]);
  expect(called('giveBackAllBut')).toHaveBeenCalledWith([uri]);
});
