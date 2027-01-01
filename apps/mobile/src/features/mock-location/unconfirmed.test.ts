import type { MockLocationNote } from '@tsynapse/api';

import { mayGoOn } from './unconfirmed';

const now = Date.parse('2026-01-01T12:00:00Z');
const note: MockLocationNote = {
  deviceId: 'phone',
  state: 'failed',
  endsAt: '2026-01-01T12:00:00Z',
  isConfirmed: false,
  isPaused: false,
  startedBy: { kind: 'device', name: 'laptop' },
  mayLastUntil: '2026-01-01T13:00:00Z',
};

test.each(['failed', 'stopped'] as const)(
  'a phone may go on after %s until it answers',
  (state) => {
    expect(mayGoOn({ ...note, state }, now)).toBe(true);
    expect(mayGoOn({ ...note, state, isConfirmed: true }, now)).toBe(false);
    expect(mayGoOn({ ...note, state }, Date.parse(note.mayLastUntil))).toBe(false);
  },
);
