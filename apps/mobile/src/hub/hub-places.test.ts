import { savedDrafts, useDraftStore } from '@/drafts/draft-store';
import {
  savedAttachments,
  useAttachmentStore,
} from '@/features/agents/attachments/attachment-store';
import { savedComments, useCommentStore } from '@/features/agents/changes/comment-store';
import { savedLooks, useLastLookStore } from '@/features/agents/changes/last-look-store';
import { savedSeen, useSeenStore } from '@/features/agents/overview/seen-store';
import { savedAnswerers, useAnswererStore } from '@/features/agents/questions/answerer-store';
import { savedStarts, useLastStartStore } from '@/features/agents/start/last-start-store';
import { savedRecordings, useRecordingStore } from '@/features/agents/voice/recording-store';
import { lastTarget, rememberTarget } from '@/features/files/last-target';
import { savedTransfers, saveTransfer } from '@/features/files/transfers/saved-transfers';
import { savedWaiting, useWaitingStore } from '@/features/notes/waiting/waiting-store';
import { useRemoteStore } from '@/features/remote/remote-store';
import { placeOf, savedFolders, useFolderStore } from '@/features/terminals/folder-store';
import { readMarkOf } from '@/reading/read-mark';
import { storage } from '@/storage/storage';

import { placeOfHub } from './hub-places';
import { createHubRoute } from './hub-route';
import { useHubStore } from './hub-store';

const first = 'http://hub.test:7420';
const second = 'https://hub.example.ts.net';
const { saveHubUrl } = useHubStore.getState();

function use(hubUrl: string, hubId: string, before?: string) {
  saveHubUrl(hubUrl, before);
  createHubRoute(hubUrl).learn({ hubId });
}

const allDrafts = () => useDraftStore.getState().texts;

beforeEach(() => {
  storage.clearAll();
  use(first, 'hub-1', 'http://before.test:7420');
});

function leaveWorkAt(hubUrl: string) {
  const session = `${hubUrl}/one`;
  useDraftStore.getState().write(`${hubUrl}/agent/one`, `Half a thought about ${hubUrl}`);
  useWaitingStore.getState().add(hubUrl, 'Milk');
  useWaitingStore.getState().add(hubUrl, 'On my way', 'desk');
  useCommentStore
    .getState()
    .keep(session, [{ path: 'a.go', side: 'new', line: 3, content: 'x', note: 'why?' }]);
  useAttachmentStore
    .getState()
    .keep(`${hubUrl}/agent/one`, [
      { key: 'upload-1', name: 'a.png', mediaType: 'image/png', sizeBytes: 3 },
    ]);
  useRecordingStore.getState().keep(`${hubUrl}/agent/one`, {
    id: 'voice-1',
    parts: 1,
    millis: 900,
    reason: 'away',
    cancelled: false,
  });
  useSeenStore.getState().look(hubUrl, 'one', 7);
  useLastLookStore.getState().look(session, { since: 'start', turn: 2 });
  useLastStartStore.getState().remember(hubUrl, { mark: 'red', choices: {} });
  useAnswererStore
    .getState()
    .choose(hubUrl, { nodeId: 'desk', provider: 'claude', model: 'm', effort: 'high' });
  useFolderStore.getState().remember(placeOf(hubUrl, 'desk'), '/work');
  useRemoteStore.getState().selectDevice('desk');
  rememberTarget(hubUrl, { id: 'desk', name: 'Desk' });
  storage.set(readMarkOf(hubUrl, 'note'), 'note-9');
  saveTransfer({
    kind: 'download',
    id: 'download-1',
    hubUrl,
    name: 'film.mkv',
    sizeBytes: 9,
    doneBytes: 4,
    startedAt: 1,
    paused: true,
    fileId: 'f1',
    mediaType: 'video/x-matroska',
    sha256: '00',
    finished: false,
  });
}

const workNow = () => ({
  drafts: savedDrafts(),
  waiting: savedWaiting().map(({ hubUrl, body }) => [hubUrl, body]),
  comments: Object.keys(savedComments()),
  attached: Object.keys(savedAttachments()),
  recordings: Object.keys(savedRecordings()),
  seen: Object.keys(savedSeen()),
  looks: Object.keys(savedLooks()),
  starts: Object.keys(savedStarts()),
  answerers: Object.keys(savedAnswerers()),
  folders: Object.keys(savedFolders()),
  transfers: savedTransfers().map(({ hubUrl }) => hubUrl),
});

const workAt = (hubUrl: string) => ({
  drafts: { [`${hubUrl}/agent/one`]: `Half a thought about ${first}` },
  waiting: [
    [hubUrl, 'Milk'],
    [hubUrl, 'On my way'],
  ],
  comments: [`${hubUrl}/one`],
  attached: [`${hubUrl}/agent/one`],
  recordings: [`${hubUrl}/agent/one`],
  seen: [hubUrl],
  looks: [`${hubUrl}/one`],
  starts: [hubUrl],
  answerers: [hubUrl],
  folders: [`${hubUrl} desk`],
  transfers: [hubUrl],
});

test('what was typed and what was under way goes along when the hub gets another address', () => {
  leaveWorkAt(first);
  expect(workNow()).toEqual(workAt(first));
  use(second, 'hub-1', first);
  expect(workNow()).toEqual(workAt(second));
  expect(lastTarget(second)?.recipient?.id).toBe('desk');
  expect(storage.getString(readMarkOf(second, 'note'))).toBe('note-9');
  expect(storage.getAllKeys().filter((key) => key.includes(first))).toEqual([]);

  expect(allDrafts()).toEqual(savedDrafts());
  expect(useWaitingStore.getState().notes).toEqual(savedWaiting());
  expect(useCommentStore.getState().bySession).toEqual(savedComments());
  expect(useAttachmentStore.getState().byDraft).toEqual(savedAttachments());
  expect(useRecordingStore.getState().byDraft).toEqual(savedRecordings());
  expect(useSeenStore.getState().byHub).toEqual(savedSeen());
  expect(useLastLookStore.getState().looks).toEqual(savedLooks());
  expect(useLastStartStore.getState().byHub).toEqual(savedStarts());
  expect(useAnswererStore.getState().byHub).toEqual(savedAnswerers());
  expect(useFolderStore.getState().byPlace).toEqual(savedFolders());
  expect(useRemoteStore.getState().deviceId).toBe('desk');
});

test.each([0, 1, 5, 12])(
  'a move that fails after %i writes is finished by the next try',
  (writes) => {
    leaveWorkAt(first);
    const write = storage.set.bind(storage);
    let left = writes;
    const full = jest.spyOn(storage, 'set').mockImplementation((key, value) => {
      if (left === 0) throw new Error('The storage is full.');
      left -= 1;
      write(key, value);
    });
    expect(() => saveHubUrl(second, first)).toThrow('The storage is full.');
    full.mockRestore();
    expect(useHubStore.getState().hubUrl).toBe(first);
    expect(placeOfHub('hub-1')).toBe(first);
    use(second, 'hub-1', first);
    expect(workNow()).toEqual(workAt(second));
  },
);

test('another hub gets nothing, and the first one finds its work again', () => {
  leaveWorkAt(first);
  use(second, 'hub-2');
  expect(workNow()).toEqual(workAt(first));
  expect(useRemoteStore.getState().deviceId).toBeNull();
  use('http://hub.test:742', 'hub-1', placeOfHub('hub-1'));
  expect(workNow()).toEqual(workAt('http://hub.test:742'));
  use(first, 'hub-3');
  expect(workNow()).toEqual(workAt('http://hub.test:742'));
});

test('two moves in a row need no answer of the hub in between', () => {
  leaveWorkAt(first);
  saveHubUrl(second, first);
  expect(placeOfHub('hub-1')).toBe(second);
  saveHubUrl('http://hub.test:742', placeOfHub('hub-1'));
  expect(workNow()).toEqual(workAt('http://hub.test:742'));
});

test('a text that waited at the new address already is not lost', () => {
  const { write } = useDraftStore.getState();
  write(`${second}/note`, 'from last week');
  write(`${first}/note`, 'just now');
  use(second, 'hub-1', first);
  expect(allDrafts()).toEqual({
    [`${second}/note`]: 'just now',
    [`${first}/note`]: 'from last week',
  });
  use(first, 'hub-1', second);
  expect(allDrafts()[`${first}/note`]).toBe('just now');
});
