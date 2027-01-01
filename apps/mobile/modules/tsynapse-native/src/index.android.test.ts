import { requireNativeModule } from 'expo';

import { tsynapseNative as elsewhere } from './index.ts';
import { tsynapseNative } from './index.android.ts';

jest.mock('expo', () => {
  const android = {
    getHubUrl: jest.fn(() => 'http://hub.test:7420'),
    setHubUrl: jest.fn(),
    setColor: jest.fn(),
    fadeOutPicture: jest.fn(() => Promise.resolve()),
    askForNotifications: jest.fn(),
    openNotificationSettings: jest.fn(() => true),
    takeOpenedMessage: jest.fn(() => ({ category: 'files' })),
    readWirelessAdb: jest.fn(() => Promise.resolve(null)),
    askRootAboutAdb: jest.fn(() => Promise.resolve('look')),
    verifyAdbPort: jest.fn((port: number) => Promise.resolve(`verify ${port}`)),
    openAdbPort: jest.fn((port: number) => Promise.resolve(`open ${port}`)),
    closeAdbPort: jest.fn(() => Promise.resolve('close')),
    takeLockRequest: jest.fn(() => true),
    turnOn: jest.fn(() => Promise.resolve('on')),
    turnOff: jest.fn(() => Promise.resolve('off')),
    sendCodes: jest.fn((enabled: boolean) => Promise.resolve(`codes ${enabled}`)),
    setUp: jest.fn((step: string) => Promise.resolve(step === 'battery')),
    canAddWidgets: jest.fn(() => true),
    addWidget: jest.fn((kind: string) => kind === 'devices'),
    addListener: jest.fn(() => ({ remove: jest.fn() })),
    pick: jest.fn(() => Promise.resolve([])),
    pickFolder: jest.fn(() => Promise.resolve(null)),
    putDown: jest.fn(() => Promise.resolve()),
    take: jest.fn(() => Promise.resolve(null)),
    list: jest.fn(() => []),
    takeOver: jest.fn(() => Promise.resolve()),
    wake: jest.fn(),
    handsOutFiles: jest.fn(() => true),
    upload: jest.fn(() => Promise.resolve()),
    download: jest.fn(() => Promise.resolve()),
    choose: jest.fn(() => Promise.resolve()),
    pause: jest.fn(() => Promise.resolve()),
    resume: jest.fn(() => Promise.resolve()),
    takeTheHub: jest.fn(() => Promise.resolve()),
    allowMobileData: jest.fn(() => Promise.resolve()),
    open: jest.fn(() => Promise.resolve()),
    openAddress: jest.fn(() => Promise.resolve()),
    share: jest.fn(() => Promise.resolve()),
    setTargets: jest.fn(() => Promise.resolve()),
    setFetchesFiles: jest.fn(),
    tellsUse: jest.fn(() => false),
    tellUse: jest.fn(),
    canChooseLanguage: jest.fn(() => true),
    chosenLanguage: jest.fn(() => 'mn'),
    chooseLanguage: jest.fn(),
    setConnectionNotices: jest.fn(),
    letLargeFilesUseMobileData: jest.fn(),
    takeAnswersFromElsewhere: jest.fn(),
    cancel: jest.fn(() => Promise.resolve()),
    read: jest.fn(() => Promise.resolve({ step: 'current' })),
    look: jest.fn(),
    installNow: jest.fn(),
    setByItself: jest.fn(),
    setUnfinishedWork: jest.fn(),
    isOnCall: jest.fn(() => false),
    pageFailed: jest.fn(),
    appFailed: jest.fn(),
    openInstallPermission: jest.fn(() => true),
    isSupported: jest.fn(() => true),
    remove: jest.fn(() => Promise.resolve()),
    openSettings: jest.fn(() => true),
    useLock: jest.fn(),
    unsentAnswers: jest.fn(() => Promise.resolve([])),
    takeAnswer: jest.fn(() => true),
    places: jest.fn(() => Promise.resolve([])),
    addressOf: jest.fn(() => Promise.resolve('file:///a.jpg')),
    thumbnail: jest.fn(() => Promise.resolve(null)),
    openAllFilesAccess: jest.fn(() => true),
    makeFolder: jest.fn(() => Promise.resolve({ name: 'Trip', kind: 'folder' })),
    rename: jest.fn(() => Promise.resolve({ name: 'b.jpg', kind: 'file' })),
    start: jest.fn(() => Promise.resolve({ id: 'job' })),
    jobs: jest.fn(() => Promise.resolve([])),
    answer: jest.fn(() => Promise.resolve()),
    undo: jest.fn(() => Promise.resolve({ id: 'back' })),
    stop: jest.fn(() => Promise.resolve()),
    create: jest.fn(() => Promise.resolve({ state: 'there' })),
    readAloud: jest.fn(() => Promise.resolve('done')),
    stopReading: jest.fn(),
    openVoiceSettings: jest.fn(() => true),
    sign: jest.fn(() => Promise.resolve({ outcome: 'cancelled' })),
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
  expect(called('setHubUrl')).toHaveBeenLastCalledWith('http://other.test:7420', null);
  tsynapseNative.hubAddress?.set('http://hub.test:7420', 'http://other.test:7420');
  expect(called('setHubUrl')).toHaveBeenLastCalledWith(
    'http://hub.test:7420',
    'http://other.test:7420',
  );
});

test('tells the phone the color and lets a picture of the page fade', async () => {
  tsynapseNative.look?.setColor('green');
  await tsynapseNative.look?.fadeOutPicture();
  expect(called('setColor')?.mock.calls).toEqual([['green']]);
  expect(called('fadeOutPicture')).toHaveBeenCalledTimes(1);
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

test('each switch reaches its own function of the phone', () => {
  tsynapseNative.services?.setConnectionNotices(false);
  tsynapseNative.services?.letLargeFilesUseMobileData(true);
  tsynapseNative.services?.setFetchesFiles(false);
  tsynapseNative.use?.tell(true);
  expect(tsynapseNative.use?.tells()).toBe(false);
  expect(called('setConnectionNotices')?.mock.calls).toEqual([[false]]);
  expect(called('letLargeFilesUseMobileData')?.mock.calls).toEqual([[true]]);
  expect(called('setFetchesFiles')?.mock.calls).toEqual([[false]]);
  expect(called('tellUse')?.mock.calls).toEqual([[true]]);
});

test('the language is the one that Android keeps for the app', () => {
  tsynapseNative.language?.choose(null);
  expect(called('chooseLanguage')?.mock.calls).toEqual([[null]]);
  expect(tsynapseNative.language?.isSupported()).toBe(true);
  expect(tsynapseNative.language?.chosen()).toBe('mn');
});

test('hears that another device asked for the lock until it stops listening', () => {
  const heard = jest.fn();
  const stop = tsynapseNative.bubbles?.onLockAsked(heard);
  const [name, listener] = called('addListener')?.mock.calls[0] as [string, () => void];
  listener();
  expect([name, heard.mock.calls.length]).toEqual(['onLockAsked', 1]);
  expect(tsynapseNative.bubbles?.takeLockRequest()).toBe(true);
  stop?.();
  const subscription = called('addListener')?.mock.results[0]?.value as { remove: jest.Mock };
  expect(subscription.remove).toHaveBeenCalledTimes(1);
});

test('stops listening for opened messages', () => {
  const stop = tsynapseNative.push?.onOpened(() => undefined);
  const subscription = called('addListener')?.mock.results[0]?.value as { remove: jest.Mock };
  stop?.();
  expect(subscription.remove).toHaveBeenCalledTimes(1);
});

test('hears of what other apps share until it stops listening', async () => {
  const heard = jest.fn();
  const stop = tsynapseNative.share?.onShared(heard);
  const [name, listener] = called('addListener')?.mock.calls[0] as [string, () => void];
  listener();
  expect([name, heard.mock.calls.length]).toEqual(['onShared', 1]);
  expect(await tsynapseNative.share?.take()).toBeNull();
  const targets = [{ id: 'desk', name: 'Desk', isPhone: false }];
  await tsynapseNative.share?.setTargets(targets);
  expect(called('setTargets')?.mock.calls).toEqual([[targets]]);
  stop?.();
  const subscription = called('addListener')?.mock.results[0]?.value as { remove: jest.Mock };
  expect(subscription.remove).toHaveBeenCalledTimes(1);
});

test('each root request reaches its own function of the phone', async () => {
  const { root, wirelessAdb } = tsynapseNative;
  expect(await root?.turnOn()).toBe('on');
  expect(await root?.turnOff()).toBe('off');
  expect(await root?.sendCodes(true)).toBe('codes true');
  expect(await root?.setUp('battery')).toBe(true);
  expect(await wirelessAdb?.readState()).toBeNull();
  expect(await wirelessAdb?.askRoot()).toBe('look');
  expect(await wirelessAdb?.verify(5556)).toBe('verify 5556');
  expect(await wirelessAdb?.open(5556)).toBe('open 5556');
  expect(await wirelessAdb?.close()).toBe('close');
});

test('a widget is asked for by its kind', () => {
  expect(tsynapseNative.widgets?.canAdd()).toBe(true);
  expect(tsynapseNative.widgets?.add('devices')).toBe(true);
  expect(called('addWidget')).toHaveBeenCalledWith('devices');
});

test('each request about bubbles reaches its own function of the phone', async () => {
  const { bubbles } = tsynapseNative;
  called('open')?.mockResolvedValueOnce('opened');
  expect(bubbles?.isSupported()).toBe(true);
  expect(await bubbles?.open('session-1', 'Fix the tests')).toBe('opened');
  await bubbles?.remove('session-1', true);
  expect(bubbles?.openSettings()).toBe(true);
  bubbles?.useLock(5);
  bubbles?.useLock(null);
  expect(await bubbles?.unsentAnswers()).toEqual([]);
  expect(bubbles?.takeAnswer('session-1/shade', 'go on')).toBe(true);
  expect(called('open')).toHaveBeenCalledWith('session-1', 'Fix the tests');
  expect(called('remove')).toHaveBeenCalledWith('session-1', true);
  expect(called('useLock')?.mock.calls).toEqual([[5], [null]]);
  expect(called('takeAnswer')).toHaveBeenCalledWith('session-1/shade', 'go on');
});

test('each request about files reaches its own function of the phone', async () => {
  const { documents, transfers } = tsynapseNative;
  const uri = 'content://provider.test/document/1';
  const file = { uri, sizeBytes: 5, modifiedAt: null, name: 'a', mediaType: null, lasts: true };
  const options = {
    ...{ keepSeconds: null, recipientId: null, recipientName: null, toPhone: false },
    ...{ folder: null, group: null, key: null },
  };
  expect(await documents?.pick(true)).toEqual([]);
  expect(await documents?.pickFolder(500, 10_000)).toBeNull();
  await documents?.putDown(uri);
  await transfers?.takeOver([]);
  transfers?.wake();
  expect(transfers?.handsOutFiles()).toBe(true);
  await transfers?.upload('a', file, options);
  await transfers?.download([], null);
  await transfers?.choose('b', file);
  await transfers?.pause(['c']);
  await transfers?.resume(['d']);
  await transfers?.takeTheHub(['e']);
  await transfers?.cancel(['f']);
  await transfers?.allowMobileData(['g']);
  await transfers?.open('h');
  await transfers?.share('i');
  await transfers?.openAddress('http://hub.test/j', 'video/mp4', 'j.mp4');
  expect(transfers?.list()).toEqual([]);
  const files = ['pick', 'pickFolder', 'putDown', 'takeOver', 'wake'];
  const requests = [...files, 'upload', 'download', 'choose'];
  const changes = ['pause', 'resume', 'takeTheHub', 'cancel', 'allowMobileData', 'open', 'share'];
  const received = [...requests, ...changes, 'openAddress'].map((name) => called(name)?.mock.calls);
  expect(received).toEqual([
    [[true]],
    [[500, 10_000]],
    [[uri]],
    [[[]]],
    [[]],
    [['a', file, options]],
    [[[], null]],
    [['b', file]],
    [[['c']]],
    [[['d']]],
    [[['e']]],
    [[['f']]],
    [[['g']]],
    [['h']],
    [['i']],
    [['http://hub.test/j', 'video/mp4', 'j.mp4']],
  ]);
});

test('hears of changes and ends of transfers until it stops listening', () => {
  const heard = jest.fn();
  const stops = [
    tsynapseNative.transfers?.onChanged(heard),
    tsynapseNative.transfers?.onEnded(heard),
  ];
  const [changed, ended] = called('addListener')?.mock.calls as [
    string,
    (event: unknown) => void,
  ][];
  changed?.[1]({ transfers: ['a'] });
  ended?.[1]('b');
  expect([changed?.[0], ended?.[0]]).toEqual(['onChanged', 'onEnded']);
  expect(heard.mock.calls).toEqual([[['a']], ['b']]);
  for (const stop of stops) stop?.();
  for (const { value } of called('addListener')?.mock.results ?? []) {
    expect((value as { remove: jest.Mock }).remove).toHaveBeenCalledTimes(1);
  }
});

test('the update of the app is asked, watched and pressed on the phone', async () => {
  const { updates } = tsynapseNative;
  await expect(updates?.read()).resolves.toEqual({ step: 'current' });
  const listener = jest.fn();
  const stop = updates?.onChanged(listener);
  expect(called('addListener')).toHaveBeenCalledWith('onChanged', listener);
  stop?.();
  updates?.look();
  updates?.installNow();
  updates?.setByItself(false);
  updates?.setUnfinishedWork(true);
  expect(updates?.isOnCall()).toBe(false);
  expect(updates?.openInstallPermission()).toBe(true);
  expect(called('look')).toHaveBeenCalledTimes(1);
  expect(called('installNow')).toHaveBeenCalledTimes(1);
  expect(called('setByItself')?.mock.calls).toEqual([[false]]);
  expect(called('setUnfinishedWork')?.mock.calls).toEqual([[true]]);
});

test('the files of the phone are asked by place and path', async () => {
  const { explorer } = tsynapseNative;
  const request = { placeId: 'storage', path: 'Download', sort: 'size' } as const;
  await expect(explorer?.places()).resolves.toEqual([]);
  await explorer?.list(request);
  await explorer?.look('storage', 'a.jpg');
  await expect(explorer?.addressOf('storage', 'a.jpg')).resolves.toBe('file:///a.jpg');
  await expect(explorer?.thumbnail('storage', 'a.jpg')).resolves.toBeNull();
  expect(explorer?.openAllFilesAccess()).toBe(true);
  expect(called('list')?.mock.calls).toEqual([[request]]);
  expect(called('look')?.mock.calls).toEqual([['storage', 'a.jpg']]);
  expect(called('addressOf')?.mock.calls).toEqual([['storage', 'a.jpg']]);
  expect(called('thumbnail')?.mock.calls).toEqual([['storage', 'a.jpg']]);
});

test('the files of the phone are changed by jobs that tell how they go', async () => {
  const { explorer } = tsynapseNative;
  const job = {
    kind: 'move',
    items: [{ placeId: 'storage', path: 'a.jpg' }],
    to: { placeId: 'storage', path: 'Trip' },
  } as const;
  await explorer?.makeFolder('storage', '', 'Trip');
  await explorer?.rename('storage', 'a.jpg', 'b.jpg');
  await expect(explorer?.start(job)).resolves.toEqual({ id: 'job' });
  await explorer?.answer('job', 'both', true);
  await explorer?.undo('job');
  await explorer?.stop('job');
  await expect(explorer?.jobs()).resolves.toEqual([]);
  expect(called('makeFolder')?.mock.calls).toEqual([['storage', '', 'Trip']]);
  expect(called('rename')?.mock.calls).toEqual([['storage', 'a.jpg', 'b.jpg']]);
  expect(called('start')?.mock.calls).toEqual([[job]]);
  expect(called('answer')?.mock.calls).toEqual([['job', 'both', true]]);
  const heard = jest.fn();
  const stop = explorer?.onJobChanged(heard);
  const [event, tell] = called('addListener')?.mock.calls[0] as [string, (event: unknown) => void];
  tell({ jobId: 'job' });
  stop?.();
  expect([event, heard.mock.calls]).toEqual(['onJobChanged', [['job']]]);
});

test('the key of the owner signs the statement that the page shows', async () => {
  const { ownerKey } = tsynapseNative;
  const statement = {
    ...{ action: 'test.action', subject: 'session-1', about: 'Fix the tests' },
    ...{ computer: 'nDESK1CNTRL', computerName: 'desk', number: 'AAgQ', until: 1_767_323_045 },
  };
  await ownerKey?.read();
  expect(called('read')).toHaveBeenCalledTimes(1);
  expect(await ownerKey?.create()).toEqual({ state: 'there' });
  expect(await ownerKey?.sign(statement, 'Cancel')).toEqual({ outcome: 'cancelled' });
  expect(called('sign')?.mock.calls).toEqual([[statement, 'Cancel']]);
});

test('stops every text that it read aloud so far, also one that has not begun', async () => {
  const { aloud } = tsynapseNative;
  await expect(aloud?.read('en', ['Hello.'])).resolves.toBe('done');
  const [number] = called('readAloud')?.mock.lastCall as [number];
  expect(called('readAloud')).toHaveBeenLastCalledWith(number, 'en', ['Hello.']);
  aloud?.stop();
  expect(called('stopReading')).toHaveBeenLastCalledWith(number);
  void aloud?.read('en', ['Again.']);
  expect(called('readAloud')).toHaveBeenLastCalledWith(number + 1, 'en', ['Again.']);
  expect(aloud?.openVoiceSettings()).toBe(true);
});
