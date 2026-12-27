import type { Note } from '@tsynapse/api';

import type { EveryAnswer } from './answer-types.ts';
import { at, idOf, words } from './basics.ts';

const nameOf = (deviceId: string) => `${deviceId}.example.test`;

const said = (index: number, deviceId: string, recipientId: string, body: string): Note => ({
  id: idOf(540 - index),
  deviceId,
  deviceName: nameOf(deviceId),
  recipientId,
  createdAt: at(-9 * (index + 1)),
  body,
});

const there = (note: Note): Note => ({ ...note, deliveredAt: note.createdAt });

const withLaptop: readonly Note[] = [
  said(0, 'phone', 'laptop', 'Then leave it on tonight.'),
  there(said(1, 'laptop', 'phone', 'Yes, but the last part runs until ten.')),
  there(said(2, 'laptop', 'phone', words.repeat(2))),
  there(said(3, 'phone', 'laptop', 'Is the export done?')),
];

const fromServer = there(said(4, 'server', 'phone', 'The disk is nearly full.'));

const chatOf = (deviceId: string, latest?: Note) => ({
  deviceId,
  deviceName: nameOf(deviceId),
  takesMessages: true,
  ...(latest ? { latest } : {}),
});

export const chatsAnswers = {
  '/chats': {
    items: [chatOf('laptop', withLaptop[0]), chatOf('server', fromServer), chatOf('desktop')],
  },
} satisfies Partial<EveryAnswer>;

export const answersOfOneChat = {
  '/notes?with=laptop': { items: withLaptop },
  '/notes?with=server': { items: [fromServer] },
  '/notes?with=desktop': { items: [] },
};
