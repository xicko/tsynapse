import { act } from '@testing-library/react-native';

import { useHubStore } from '@/hub/hub-store';
import { storage, storageKeys } from '@/storage/storage';

import {
  mayHoldSecret,
  mostRecentCommands,
  readCommands,
  suggestionsFor,
  withCommand,
  type RecentCommand,
} from './recent-commands';
import { createRemoteStore } from './remote-store';

const home = 'http://home.test:7420';
const other = 'http://other.test:7420';

const texts = (commands: readonly RecentCommand[]) => commands.map(({ text }) => text);
const useAddress = (hubUrl: string) => act(() => useHubStore.getState().saveHubUrl(hubUrl));
const memoryOf = (store: ReturnType<typeof createRemoteStore>) => {
  const { deviceId, section, commands } = store.getState();
  return { deviceId, section, commands };
};
const empty = { deviceId: null, section: null, commands: [] };

describe('the list', () => {
  test('has every command once, the newest first, with the phones it ran on', () => {
    const ran = [
      ['shell id', 'phone'],
      ['shell date', 'phone'],
      ['shell id', 'tablet'],
    ] as const;
    const commands = ran.reduce<readonly RecentCommand[]>(
      (list, [text, deviceId]) => withCommand(list, text, deviceId),
      [],
    );
    expect(commands).toEqual([
      { text: 'shell id', deviceIds: ['tablet', 'phone'] },
      { text: 'shell date', deviceIds: ['phone'] },
    ]);
  });

  test('does not grow without end', () => {
    const ran = Array.from({ length: mostRecentCommands + 5 }, (_, index) => `shell ${index}`);
    const commands = ran.reduce<readonly RecentCommand[]>(
      (list, text) => withCommand(list, text, 'phone'),
      [],
    );
    expect(texts(commands)).toEqual([...ran].reverse().slice(0, mostRecentCommands));
  });

  test.each([
    'shell input text 1234',
    'shell "input  text hunter"',
    'shell \'in\'put te"xt" 1234',
    'shell input keyevent 8 9 10',
    'shell input -d 0 text 1234',
    'shell locksettings verify --old 1234',
    'shell settings put secure my_password x',
    'shell am broadcast --es TOKEN abc',
    'shell cmd wifi connect-network home wpa2 letmein1',
    'shell curl https://me:hidden@example.com',
    'shell curl https://example.com -u me:a',
    'shell curl -H "Authorization: Basic abc" https://example.com',
  ])('leaves out %s', (text) => {
    expect(mayHoldSecret(text)).toBe(true);
    expect(withCommand([], text, 'phone')).toEqual([]);
  });

  test.each([
    'shell dumpsys battery',
    'shell ping -c 3 example.com',
    'shell pm list packages --user 0',
    'shell input tap 100 200',
    'logcat -t 200',
  ])('keeps %s', (text) => {
    expect(mayHoldSecret(text)).toBe(false);
  });

  test.each([null, 7, {}, [null, 7, {}, { text: '' }, { text: 'x', deviceIds: 'phone' }]])(
    'that is broken counts as empty: %j',
    (saved) => expect(readCommands(saved)).toEqual([]),
  );
});

describe('what the field offers', () => {
  const commands: readonly RecentCommand[] = [
    { text: 'shell df -h', deviceIds: ['tablet'] },
    { text: 'shell dumpsys battery', deviceIds: ['phone'] },
    { text: 'shell date', deviceIds: ['phone', 'tablet'] },
  ];

  test('is what ran on this phone while nothing is typed', () => {
    expect(suggestionsFor(commands, 'phone', '')).toEqual(['shell dumpsys battery', 'shell date']);
    expect(suggestionsFor(commands, 'new', ' ')).toEqual([]);
  });

  test('is what matches the typed text, from this phone first', () => {
    expect(suggestionsFor(commands, 'phone', 'SHELL D')).toEqual([
      'shell dumpsys battery',
      'shell date',
      'shell df -h',
    ]);
    expect(suggestionsFor(commands, 'phone', 'shell date')).toEqual([]);
  });
});

describe('the memory', () => {
  beforeEach(() => useAddress(home));

  test('is there after a restart of the app', () => {
    const before = createRemoteStore();
    before.getState().selectDevice('phone');
    before.getState().showSection('terminal');
    before.getState().rememberCommand('shell id', 'phone');
    expect(memoryOf(createRemoteStore())).toEqual({
      deviceId: 'phone',
      section: 'terminal',
      commands: [{ text: 'shell id', deviceIds: ['phone'] }],
    });
  });

  test('belongs to one hub and is gone when the address is another one', () => {
    const store = createRemoteStore();
    store.getState().selectDevice('phone');
    store.getState().rememberCommand('shell id', 'phone');
    useAddress(other);
    expect(memoryOf(store)).toEqual(empty);
    expect(storage.getString(storageKeys.remoteMemory)).toBeUndefined();
    useAddress(home);
    expect(memoryOf(createRemoteStore())).toEqual(empty);
  });

  test('loses one command or all of them on request', () => {
    const store = createRemoteStore();
    for (const text of ['shell a', 'shell b', 'shell c']) {
      store.getState().rememberCommand(text, 'phone');
    }
    store.getState().forgetCommand('shell b');
    expect(texts(createRemoteStore().getState().commands)).toEqual(['shell c', 'shell a']);
    store.getState().forgetCommands();
    expect(createRemoteStore().getState().commands).toEqual([]);
    expect(storage.getString(storageKeys.remoteMemory)).not.toContain('shell');
  });

  test('brings forgotten commands back below newer ones, and never to another hub', () => {
    const store = createRemoteStore();
    for (const text of ['shell a', 'shell b', 'shell c']) {
      store.getState().rememberCommand(text, 'phone');
    }
    const bringOneBack = store.getState().forgetCommand('shell b');
    bringOneBack();
    expect(texts(store.getState().commands)).toEqual(['shell c', 'shell b', 'shell a']);
    const bringAllBack = store.getState().forgetCommands();
    store.getState().rememberCommand('shell d', 'phone');
    store.getState().rememberCommand('shell a', 'tablet');
    bringAllBack();
    expect(texts(store.getState().commands)).toEqual(['shell d', 'shell c', 'shell b', 'shell a']);
    expect(store.getState().commands.at(-1)?.deviceIds).toEqual(['tablet']);
    const bringBackElsewhere = store.getState().forgetCommands();
    useAddress(other);
    bringBackElsewhere();
    expect(store.getState().commands).toEqual([]);
  });

  test.each(['', '{', '7', 'null', '[]'])('that is broken counts as empty: "%s"', (saved) => {
    storage.set(storageKeys.remoteMemory, saved);
    expect(memoryOf(createRemoteStore())).toEqual(empty);
  });
});
