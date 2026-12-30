import type {
  ExplorerEntry,
  ExplorerFolder,
  ExplorerJob,
  ExplorerPlace,
  ExplorerServerCheck,
} from '@tsynapse/api';

import type { EveryAnswer } from './answer-types.ts';
import { at, idOf, listOf } from './basics.ts';

const onADisk = ['write', 'trash', 'thumbnails', 'watch', 'search', 'links', 'zip'] as const;
const home = '/home/someone';

const placeOf = (
  id: string,
  kind: ExplorerPlace['kind'],
  more: Partial<ExplorerPlace> = {},
): ExplorerPlace => ({ id, kind, state: 'ready', can: [...onADisk], ...more });

const places = [
  placeOf('home', 'home', {
    folder: home,
    freeBytes: 120_000_000_000,
    totalBytes: 500_000_000_000,
  }),
  placeOf('documents', 'documents', { folder: `${home}/Documents` }),
  placeOf('downloads', 'downloads', { folder: `${home}/Downloads` }),
  placeOf('pictures', 'pictures', {
    state: 'needs_right',
    reason: 'macOS asks on its screen before a program may read this folder',
  }),
  placeOf('disk:backup', 'disk', {
    name: 'Backup of the last ten years',
    folder: '/mnt/backup',
    freeBytes: 0,
    totalBytes: 2_000_000_000_000,
  }),
  placeOf('system', 'system', { folder: '/', can: ['watch', 'links'] }),
  placeOf('trash', 'trash', { can: ['write'] }),
  placeOf('server:nas', 'server', {
    name: 'nas',
    server: 'smb',
    can: ['write', 'thumbnails'],
    address: { host: 'nas.example', login: 'ada', folder: 'photos', isEncrypted: true },
  }),
  placeOf('server:old', 'server', {
    name: 'old server',
    server: 'sftp',
    state: 'changed_key',
    reason: 'the server shows another key than before',
    can: [],
  }),
  placeOf('server:away', 'server', {
    name: 'garden',
    server: 'webdav',
    state: 'unreachable',
    reason: 'nothing answers at this address',
    can: [],
  }),
] satisfies ExplorerPlace[];

const entryOf = (
  name: string,
  kind: ExplorerEntry['kind'],
  more: Partial<ExplorerEntry> = {},
): ExplorerEntry => ({ name, kind, changedAt: at(-60 * (1 + (name.length % 40))), ...more });

const archive = 'old plans.zip';
const entries = [
  entryOf('A folder with a name that is so long that it needs more than one line', 'folder'),
  entryOf('Photos', 'folder'),
  entryOf('.config', 'folder', { isHidden: true }),
  entryOf('to the photos', 'link', { leadsTo: 'folder' }),
  entryOf('to nowhere', 'link', { leadsTo: 'nothing' }),
  entryOf('.env', 'file', { isHidden: true, sizeBytes: 120 }),
  entryOf('100%_sure*.txt', 'file', { sizeBytes: 0 }),
  entryOf('caf‛E9.txt', 'file', { sizeBytes: 5 }),
  entryOf('holiday.mp4', 'file', { sizeBytes: 5_400_000_000, hasThumbnail: true }),
  entryOf('line\nbreak.txt', 'file', { sizeBytes: 12 }),
  entryOf(archive, 'file', { sizeBytes: 48_000_000, isArchive: true }),
  entryOf('plan-of-the-garden.pdf', 'file', { sizeBytes: 1_200_000, isReadOnly: true }),
  ...listOf(12, (index) =>
    entryOf(`roses ${index + 1}.jpg`, 'file', {
      sizeBytes: 2_400_000 + index,
      hasThumbnail: true,
    }),
  ),
  entryOf('socket', 'other'),
  entryOf('Монгол үсэг.txt', 'file', { sizeBytes: 48 }),
] satisfies ExplorerEntry[];

const packed = [
  entryOf('Drawings', 'folder'),
  entryOf('A house with a name that is so long that it needs more than one line.jpg', 'file', {
    sizeBytes: 2_400_000,
    hasThumbnail: true,
  }),
  entryOf('costs.txt', 'file', { sizeBytes: 900 }),
  entryOf('more plans.zip', 'file', { sizeBytes: 1_200_000 }),
  entryOf('way out', 'link', { leadsTo: 'nothing' }),
] satisfies ExplorerEntry[];

const inside = {
  items: packed,
  total: packed.length,
  mark: 'made-up',
  canWrite: false,
  archive,
  notShown: { count: 3, why: 'leads_out' },
} satisfies ExplorerFolder;

const jobOf = (number: number, more: Partial<ExplorerJob>): ExplorerJob => ({
  id: idOf(number),
  deviceId: 'laptop',
  kind: 'copy',
  state: 'running',
  names: ['Photos', 'holiday.mp4', 'plan-of-the-garden.pdf'],
  itemCount: 12,
  doneFiles: 40,
  doneBytes: 1_200_000_000,
  problems: [],
  problemCount: 0,
  canUndo: false,
  startedAt: at(-3),
  ...more,
});

const jobs = [
  jobOf(701, { files: 120, bytes: 6_600_000_000, current: 'roses 7.jpg' }),
  jobOf(702, {
    kind: 'move',
    state: 'asks',
    toDeviceId: 'server',
    names: ['roses 1.jpg'],
    itemCount: 1,
    question: {
      name: 'roses 1.jpg',
      here: entryOf('roses 1.jpg', 'file', { sizeBytes: 2_400_000 }),
      there: entryOf('roses 1.jpg', 'file', { sizeBytes: 1_100_000, changedAt: at(-90_000) }),
    },
  }),
  jobOf(703, { kind: 'measure', state: 'waiting', names: ['Photos'], itemCount: 1, doneFiles: 0 }),
  jobOf(704, {
    kind: 'trash',
    state: 'done',
    names: ['old plans'],
    itemCount: 1,
    canUndo: true,
    endedAt: at(-2),
  }),
  jobOf(705, {
    kind: 'delete',
    state: 'failed',
    names: ['locked.txt'],
    itemCount: 1,
    doneFiles: 0,
    doneBytes: 0,
    problems: [{ path: 'locked.txt', code: 'denied', reason: 'the account may not do it' }],
    problemCount: 1,
    endedAt: at(-1),
  }),
  jobOf(706, {
    deviceId: 'server',
    kind: 'trash',
    state: 'done',
    names: ['old plans.zip'],
    itemCount: 1,
    canUndo: true,
    startedAt: at(-5),
    endedAt: at(-4),
  }),
  jobOf(707, {
    deviceId: 'server',
    kind: 'move',
    state: 'done',
    names: ['A folder with a name that is so long that it needs more than one line', 'Photos'],
    itemCount: 2,
    canUndo: true,
    startedAt: at(-50),
    endedAt: at(-45),
  }),
  jobOf(708, {
    deviceId: 'server',
    state: 'stopped',
    canUndo: true,
    startedAt: at(-200),
    endedAt: at(-180),
  }),
  jobOf(709, {
    deviceId: 'desktop',
    state: 'failed',
    names: ['holiday.mp4'],
    itemCount: 1,
    doneFiles: 0,
    canRetry: true,
    problems: [
      { path: 'Videos/holiday.mp4', code: 'unreachable', reason: 'the server does not answer' },
    ],
    problemCount: 1,
    startedAt: at(-14),
    endedAt: at(-6),
  }),
  jobOf(710, {
    deviceId: 'old-laptop',
    names: ['holiday.mp4'],
    itemCount: 1,
    doneFiles: 0,
    files: 1,
    bytes: 5_400_000_000,
    current: 'holiday.mp4',
    isAway: true,
  }),
] satisfies ExplorerJob[];

export const manyPictures = (count = 10_000): readonly ExplorerEntry[] =>
  listOf(count, (index) =>
    entryOf(`IMG_${index + 1}.jpg`, 'file', { sizeBytes: 3_000_000 + index, hasThumbnail: true }),
  );

export const explorerAnswers = {
  '/explorer/places': { items: places },
  '/explorer/entries': { items: entries, total: entries.length, mark: 'made-up', canWrite: true },
  '/explorer/entry': {
    ...entryOf('plan-of-the-garden.pdf', 'file', { sizeBytes: 1_200_000 }),
    folder: home,
    createdAt: at(-90_000),
  },
  '/explorer/jobs': { items: jobs },
} satisfies Partial<EveryAnswer>;

const check: ExplorerServerCheck = {
  state: 'changed_key',
  reason: 'the server shows another key than before',
  fingerprint: '256 SHA256:exampleExampleExampleExampleExampleExample0 (ED25519)',
};

const closed = (code: string, detail: string) => ({
  refusal: { status: 422, type: `urn:tsynapse:explorer:${code}`, detail },
});

export const answersOfPlaces = {
  '/explorer/server-checks': check,
  [`/explorer/entries?path=${archive}`]: inside,
  '/explorer/entries?path=empty.zip': {
    items: [],
    total: 0,
    mark: 'made-up',
    canWrite: false,
    archive: 'empty.zip',
  },
  '/explorer/entries?path=locked.zip': closed('locked', 'it is locked with a password'),
  '/explorer/entries?path=damaged.zip': closed(
    'damaged',
    'it is damaged, or it is another kind of file',
  ),
  '/explorer/entries?path=large.zip': closed('too-large', 'it has too many entries to show here'),
  [`/explorer/entry?path=${archive}/more plans.zip`]: entryOf('more plans.zip', 'file', {
    sizeBytes: 1_200_000,
  }),
};
