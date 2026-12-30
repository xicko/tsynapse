import type { File, FileArrival, FolderState } from '@tsynapse/api';

import type { EveryAnswer } from './answer-types.ts';
import { at, checksum, idOf, ids, listOf } from './basics.ts';

const fileOf = (number: number, name: string, mediaType: string, more: Partial<File> = {}) =>
  ({
    id: idOf(number),
    deviceId: 'laptop',
    name,
    mediaType,
    sizeBytes: 1_200_000 * (1 + (number % 7)),
    sha256: checksum,
    createdAt: at(-30 * (number % 50)),
    ...more,
  }) satisfies File;

const files = [
  fileOf(231, 'How the cart works.html', 'text/html', {
    projectName: 'shop',
    sizeBytes: 24_000,
    createdAt: at(-1),
    isPage: true,
    viewType: 'text/html',
  }),
  fileOf(201, 'plan-of-the-garden.pdf', 'application/pdf', {
    recipientId: 'phone',
    deliveredAt: at(-20),
  }),
  fileOf(202, 'roses.jpg', 'image/jpeg', { deviceId: 'phone', hasThumbnail: true }),
  fileOf(203, 'holiday.mp4', 'video/mp4'),
  ...listOf(20, (index) => fileOf(204 + index, `notes-${index}.txt`, 'text/plain')),
];

const waiting = fileOf(230, 'recipes.zip', 'application/zip', {
  recipientId: 'desktop',
  deliveryProblem: 'The computer is off.',
});

const group = {
  id: ids.group,
  name: 'pictures of the garden',
  deviceId: 'phone',
  recipientId: 'laptop',
  createdAt: at(-90),
  arrivedAt: at(-88),
  arrived: 12,
  count: 12,
  delivered: 12,
  previews: [idOf(202)],
  sizeBytes: 38_000_000,
};

const arrivalOf = (index: number): FileArrival => ({
  id: idOf(260 + index),
  name: `scan-${index}.pdf`,
  arrivedAt: at(-15 * (index + 1)),
  recipientId: 'laptop',
  senderId: 'phone',
  sizeBytes: 640_000,
  way: index % 2 === 0 ? 'direct' : 'hub',
});

const stateOf = (nodeId: string, state: FolderState['state']): FolderState => ({
  folderId: ids.folder,
  nodeId,
  state,
  since: at(-40),
  files: 214,
  bytes: 96_000_000,
});

export const fileAnswers = {
  '/files': { items: files },
  '/files/{fileId}': fileOf(7, 'report.html', 'text/html', { isPage: true, viewType: 'text/html' }),
  '/file-entries': { items: [{ group }, ...files.map((file) => ({ file }))] },
  '/file-groups/{groupId}': group,
  '/file-arrivals': { items: listOf(5, arrivalOf) },
  '/file-space': {
    totalBytes: 500e9,
    freeBytes: 210e9,
    availableBytes: 200e9,
    usedBytes: 4e9,
    undeliveredSeconds: 2_592_000,
  },
  '/waiting-files': { items: [waiting] },
  '/file-offers/{offerId}': { id: idOf(231), state: 'closed' },
  '/uploads/{uploadId}': {
    id: idOf(240),
    sizeBytes: 9_000_000,
    receivedBytes: 3_000_000,
    maxChunkBytes: 8_000_000,
    expiresAt: at(600),
  },
  '/folders': {
    items: [
      {
        id: ids.folder,
        name: 'Documents',
        createdAt: at(-9_000),
        computers: [
          { nodeId: 'laptop', path: '/Users/someone/Documents', kept: true },
          { nodeId: 'server', path: '/srv/documents', kept: true },
        ],
      },
      {
        id: idOf(252),
        name: 'Notes',
        createdAt: at(-7_000),
        computers: [
          { nodeId: 'server', path: '~/Notes', kept: true },
          { nodeId: 'desktop', path: '~/Notes', kept: true },
        ],
      },
      {
        id: idOf(251),
        name: 'Pictures',
        createdAt: at(-8_000),
        computers: [
          { nodeId: 'laptop', path: '/Users/someone/Pictures', kept: true },
          { nodeId: 'desktop', path: 'C:\\Users\\someone\\Pictures', kept: true },
        ],
      },
    ],
  },
  '/folder-states': {
    items: [
      { ...stateOf('laptop', 'in_sync'), others: ['server'] },
      { ...stateOf('server', 'in_sync'), others: ['laptop'] },
      { ...stateOf('laptop', 'ahead'), folderId: idOf(251), files: 12 },
      { ...stateOf('desktop', 'untold'), folderId: idOf(251), reason: 'silent' },
    ],
  },
} satisfies Partial<EveryAnswer>;
