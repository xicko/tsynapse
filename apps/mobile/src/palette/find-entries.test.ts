import { X } from '@tamagui/lucide-icons';

import type { Entry } from './entry';
import { findEntries } from './find-entries';

const entry = (label: string, part: Partial<Entry> = {}): Entry => ({
  id: label,
  kind: 'Device',
  label,
  icon: X,
  run: () => undefined,
  ...part,
});

const entries = [
  entry('Wake office-pc', { kind: 'Action' }),
  entry('office-pc', { detail: 'Offline · Windows 11', words: '100.64.0.9' }),
  entry('Schedules', { kind: 'Page', words: 'crons' }),
  entry('backoffice', { detail: 'Online' }),
  entry('Déjà vu.mp4', { kind: 'File' }),
];

const found = (typed: string) => findEntries(entries, typed).map(({ label }) => label);

test.each([
  ['office', ['office-pc', 'Wake office-pc', 'backoffice']],
  ['PC wake', ['Wake office-pc']],
  ['pc', ['Wake office-pc', 'office-pc']],
  ['windows', ['office-pc']],
  ['100.64', ['office-pc']],
  ['crons', ['Schedules']],
  ['deja', ['Déjà vu.mp4']],
  ['file', ['Déjà vu.mp4']],
  ['office wake zebra', []],
])('"%s" finds %j', (typed, labels) => {
  expect(found(typed)).toEqual(labels);
});

test('shows at most 30', () => {
  const many = Array.from({ length: 40 }, (_, index) => entry(`phone ${index}`));
  expect(findEntries(many, 'phone')).toHaveLength(30);
});
