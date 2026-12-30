import { X } from '@tamagui/lucide-icons';

import type { Entry } from './entry';
import { findEntries } from './find-entries';
import {
  wordsOfAbout,
  wordsOfAgents,
  wordsOfAgentSettings,
  wordsOfCopied,
  wordsOfHub,
  wordsOfMessages,
  wordsOfSecurity,
  wordsOfThisDevice,
} from './words-of-settings';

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

test.each([
  ['Tell me when devices come or go', 'Messages'],
  ['Tell me when the hub is away', 'Messages'],
  ['Pictures by themselves', 'Copied'],
  ['Quiet while a computer is in use', 'Messages'],
  ['Ring only on the phone in use', 'Messages'],
  ['Let agents read notifications', 'Settings for agents'],
  ['Shell on this computer', 'This device'],
  ['Stay awake while working', 'This device'],
  ['Control phones through this computer', 'This device'],
  ['Agents continue after a restart or a limit', 'Settings for agents'],
  ['Remove finished worktrees', 'Settings for agents'],
  ['Another choice for one computer', 'Settings for agents'],
  ['Suggest the next message', 'Settings for agents'],
  ['Allowed commands', 'Settings for agents'],
  ['Always allowed', 'Settings for agents'],
  ['Workers on other computers', 'Settings for agents'],
  ['Үргэлж зөвшөөрсөн', 'Settings for agents'],
  ['ажилтан', 'Settings for agents'],
  ['Accounts and limits', 'Agents'],
  ['What agents take', 'Agents'],
  ['Share what I copy', 'Copied'],
  ['Change hub address', 'Hub'],
  ['Backups', 'Hub'],
  ['Wake on LAN', 'Hub'],
  ['Licenses', 'About'],
  ['What is noted', 'Security'],
  ['Background services', 'This device'],
  ['NFC tags', 'This device'],
])('the title a setting had before, "%s", finds %s', (typed, page) => {
  const places = [
    entry('This device', { words: wordsOfThisDevice }),
    entry('About', { words: wordsOfAbout }),
    entry('Agents', { words: wordsOfAgents }),
    entry('Settings for agents', { words: wordsOfAgentSettings }),
    entry('Copied', { words: wordsOfCopied }),
    entry('Hub', { words: wordsOfHub }),
    entry('Messages', { words: wordsOfMessages }),
    entry('Security', { words: wordsOfSecurity }),
  ];
  expect(findEntries(places, typed).map(({ label }) => label)).toEqual([page]);
});
