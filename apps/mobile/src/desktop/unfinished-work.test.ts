import { renderHook } from '@testing-library/react-native';
import { useTypedText } from '@tsynapse/ui';
import { Platform } from 'react-native';

import { useAttachmentStore } from '@/features/agents/attachments/attachment-store';
import { chosenFrom, dropUnknownSources } from '@/features/files/on-device/sources.web';
import { browserFile } from '@/features/files/testing/browser-file';
import { contentOf } from '@/features/files/testing/content';
import {
  onlyTransfer,
  phaseOf,
  settle,
  startEngine,
  stopEngines,
  until,
} from '@/features/files/testing/engine-harness';
import { FakeFiles } from '@/features/files/testing/fake-files';
import { holdTerminal } from '@/features/terminals/connection/held-terminals';
import { hubLink } from '@/features/terminals/connection/hub-link';
import {
  createTerminalConnection,
  type ConnectionState,
} from '@/features/terminals/connection/terminal-connection';
import { installFakeHub } from '@/testing/fake-hub';

import { holdsUnsentWork, useKeepUnfinishedWork, useTellLostWork } from './unfinished-work';

jest.mock('@/features/files/on-device/downloads', () =>
  jest.requireActual<object>('@/features/files/on-device/downloads.web'),
);
jest.mock('@/features/files/on-device/sources', () =>
  jest.requireActual<object>('@/features/files/on-device/sources.web'),
);

const hub = installFakeHub();
const before = { window: globalThis.window, document: globalThis.document };
let page: EventTarget;

const mayClose = () => page.dispatchEvent(new Event('beforeunload', { cancelable: true }));
const losesNothing = () => page.dispatchEvent(new Event('lose-work', { cancelable: true }));
const showField = (value: string) => {
  const field = { value, readOnly: false };
  globalThis.document = { querySelectorAll: () => [field] } as unknown as Document;
};

beforeEach(() => {
  jest.useFakeTimers();
  jest.replaceProperty(Platform, 'OS', 'web');
  page = new EventTarget();
  Object.assign(globalThis, { window: page });
  showField('');
});

afterEach(() => {
  stopEngines();
  Object.assign(globalThis, before);
  jest.restoreAllMocks();
  jest.useRealTimers();
});

test('typed text keeps the page open', () => {
  const { unmount } = renderHook(useKeepUnfinishedWork);
  expect(mayClose()).toBe(true);
  showField('half a note');
  expect(mayClose()).toBe(false);
  unmount();
  expect(mayClose()).toBe(true);
});

test('a search or a draft is not lost with the page, but a typed answer is', () => {
  const { rerender, unmount } = renderHook(
    ({ answer }: { readonly answer: string }) => {
      useTellLostWork();
      useKeepUnfinishedWork(holdsUnsentWork);
      useTypedText(answer);
    },
    { initialProps: { answer: '' } },
  );
  showField('a search');
  expect(losesNothing()).toBe(true);
  expect(mayClose()).toBe(true);
  rerender({ answer: 'yes, but' });
  expect(losesNothing()).toBe(false);
  expect(mayClose()).toBe(false);
  unmount();
  expect(losesNothing()).toBe(true);
});

test('a paused upload keeps the page open, because only the page has its file', async () => {
  const files = new FakeFiles(hub);
  files.uploadLimit = 10_000;
  files.beforeAppend = () => new Promise(() => undefined);
  const { unmount } = renderHook(() => {
    useKeepUnfinishedWork();
    useTellLostWork();
  });
  const { engine } = startEngine(hub);
  await engine.upload(chosenFrom(browserFile('holiday.mp4', contentOf(50_000))));
  await until(() => files.chunks.length === 1);
  const { id } = onlyTransfer(engine).record;
  engine.pause(id);
  await settle(100);
  expect(phaseOf(engine)).toBe('paused');
  expect(mayClose()).toBe(false);
  expect(losesNothing()).toBe(false);

  files.beforeAppend = () => undefined;
  engine.resume(id);
  await until(() => phaseOf(engine) === 'none');
  expect(mayClose()).toBe(true);
  unmount();
});

test('an upload whose file is gone does not keep the page open', async () => {
  const files = new FakeFiles(hub);
  files.beforeAppend = () => new Promise(() => undefined);
  const { unmount } = renderHook(useKeepUnfinishedWork);
  const { engine } = startEngine(hub);
  await engine.upload(chosenFrom(browserFile('holiday.mp4', contentOf(50_000))));
  await until(() => files.chunks.length === 1);
  engine.pause(onlyTransfer(engine).record.id);
  dropUnknownSources(new Set());
  expect(phaseOf(engine)).toBe('paused');
  expect(mayClose()).toBe(true);
  unmount();
});

test('a picture of a message keeps the page open until the hub has it or refuses it', () => {
  const { unmount } = renderHook(() => {
    useKeepUnfinishedWork(holdsUnsentWork);
    useTellLostWork();
  });
  const { tell, settle: finish } = useAttachmentStore.getState();
  const isHeld = () => !mayClose() && !losesNothing();
  const isFree = () => mayClose() && losesNothing();
  tell('picture', { name: 'preparing' });
  expect(isHeld()).toBe(true);
  tell('picture', { name: 'uploading', share: 0.5 });
  expect(isHeld()).toBe(true);
  tell('picture', { name: 'failed', problem: 'The hub did not get it.', again: true });
  expect(isHeld()).toBe(true);
  tell('picture', { name: 'failed', problem: 'It is too large.', again: false });
  expect(isFree()).toBe(true);
  tell('picture', { name: 'uploading', share: 0 });
  finish('picture');
  expect(isFree()).toBe(true);
  unmount();
});

test('an open terminal keeps the page open, because it would close soon after the page', () => {
  const { unmount } = renderHook(useKeepUnfinishedWork);
  const connection = createTerminalConnection(
    hubLink(() => 'ws://hub.test'),
    {
      onReplay: () => undefined,
      onOutput: () => undefined,
      stillExists: () => Promise.resolve(true),
    },
  );
  const show = (kind: Exclude<ConnectionState['kind'], 'exited'>) =>
    jest.spyOn(connection, 'getState').mockReturnValue({ kind });
  const letGo = holdTerminal(connection);
  for (const kind of ['connecting', 'open', 'waiting'] as const) {
    show(kind);
    expect(mayClose()).toBe(false);
    expect(losesNothing()).toBe(true);
  }
  for (const kind of ['idle', 'replaced', 'gone', 'refused'] as const) {
    show(kind);
    expect(mayClose()).toBe(true);
  }
  show('open');
  letGo();
  expect(mayClose()).toBe(true);
  unmount();
});
