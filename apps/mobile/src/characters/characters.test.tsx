import type { AgentSession, Device, UpdateDeviceConfigInputBody } from '@tsynapse/api';
import { fireEvent, screen } from '@testing-library/react-native';

import { computer } from '@/features/agents/testing/fake-agents';
import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

import { characters, rowsOf } from './characters';
import { cellPixels, columns } from './sprite-sheet';

type Bytes = { readonly readUInt32BE: (from: number) => number };
type Files = {
  readonly readFileSync: ((file: string, encoding: 'utf8') => string) & ((file: string) => Bytes);
};

const { readFileSync } = jest.requireActual<Files>('node:fs');
const hub = installFakeHub();
let attic: Device;

beforeEach(() => {
  attic = createDevice({ id: 'attic', os: 'linux', config: { character: 'penguin' } });
  const tower = createDevice({ id: 'tower', os: 'windows', config: { character: 'dragon' } });
  hub.answer('get', '/devices', () => ({ items: [attic, tower] }));
  hub.answer('get', '/devices/{deviceId}', () => attic);
  hub.answer('patch', '/devices/{deviceId}/config', ({ body }) => {
    attic = { ...attic, config: { ...attic.config, ...(body as UpdateDeviceConfigInputBody) } };
    return attic.config;
  });
});

const row = (name: string) => screen.findByRole('button', { name: `Character, ${name}` });
const choices = () => screen.findAllByRole('radio');

async function openChoices() {
  await openApp(hub, '/devices/attic?tab=settings');
  fireEvent.press(await row('Penguin'));
  expect(await screen.findByRole('radio', { name: 'Penguin' })).toBeChecked();
}

test('the app has a picture for each character that the hub gives, and no other', () => {
  const folder = (expect.getState().testPath ?? '').replace(/apps.mobile.+$/, '');
  const source = readFileSync(`${folder}server/internal/devices/characters.go`, 'utf8');
  const given = Array.from(source.matchAll(/^\t"([a-z-]+)",$/gm), ([, name]) => name);
  expect(given.length).toBeGreaterThan(20);
  expect(characters.map(({ name }) => name).sort()).toEqual(given.sort());
});

test.each(characters)('the picture of $name has all cells', (character) => {
  const folder = (expect.getState().testPath ?? '').replace(/src.characters.+$/, '');
  const picture = readFileSync(`${folder}assets/characters/${character.name}.png`);
  const size = [picture.readUInt32BE(16), picture.readUInt32BE(20)];
  expect(size).toEqual([columns * cellPixels, rowsOf(character) * cellPixels]);
});

test('the owner gives a device another character, or none', async () => {
  await openChoices();
  expect(await choices()).toHaveLength(characters.length + 1);
  fireEvent.press(await screen.findByRole('radio', { name: 'Dragon, also tower' }));
  expect(await row('Dragon')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('radio', { name: 'None' }));
  expect(await row('None')).toBeOnTheScreen();
  expect(screen.getByRole('radio', { name: 'None' })).toBeChecked();
  const changes = hub.requests.filter(({ method }) => method === 'PATCH');
  expect(changes.map(({ body }) => body)).toEqual([{ character: 'dragon' }, { character: 'none' }]);
});

test('an older hub has no characters', async () => {
  attic = createDevice({ id: 'attic', os: 'linux' });
  await openApp(hub, '/devices/attic?tab=settings');
  expect(await screen.findByRole('button', { name: 'Rename' })).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^Character/ })).toBeNull();
});

test.each([
  ['2 agents are working', { online: true, connected: true }],
  [undefined, { online: false, connected: false }],
  [undefined, { online: true, connected: false }],
])('the list says %s for a computer that is %p', async (text, { online, connected }) => {
  attic = { ...attic, online };
  hub.answer('get', '/nodes', { items: [computer('attic', { connected })] });
  hub.answer('get', '/agent-sessions', ({ query }) => ({
    items:
      query['state'] === 'at_work'
        ? ['one', 'two'].map((id) => ({ id, nodeId: 'attic', state: 'working' }) as AgentSession)
        : [],
  }));
  await openApp(hub, '/devices');
  expect(await screen.findByText('attic')).toBeOnTheScreen();
  if (text) {
    expect(await screen.findByText(text)).toBeOnTheScreen();
    expect(
      screen.getByRole('button', { name: new RegExp(`${text}. Show details$`) }),
    ).toBeVisible();
  } else expect(screen.queryByText(/working/)).toBeNull();
});
