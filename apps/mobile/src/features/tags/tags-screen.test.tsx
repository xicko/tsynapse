import type { NewTag, Tag } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { SheetManager } from '@tsynapse/ui/sheets';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { createJob } from '@/testing/job-fixture';
import { undoRemoval, untilRemoved } from '@/testing/removal';
import { renderWithHub } from '@/testing/render-with-hub';
import { sheetToClose } from '@/testing/sheet-to-close';

import { TagsScreen } from './tags-screen';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const code = 'AAECAwQFBgcICQoLDA0ODw';
const desk: Tag = {
  id: 'desk-tag',
  name: 'Wake desk',
  action: { kind: 'wake', deviceId: 'desk' },
  targetName: 'desk',
  createdAt: '2026-01-02T03:04:05Z',
};

const hub = installFakeHub();
let tags: Tag[] = [];

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const press = (name: string | RegExp) => fireEvent.press(button(name));
const choose = (name: string | RegExp) => fireEvent.press(screen.getByRole('radio', { name }));
const bodies = (method: string) =>
  hub.requests.filter((request) => request.method === method).map(({ body }) => body);

beforeEach(() => {
  jest.useFakeTimers();
  tags = [];
  resetPhone();
  phone.nfc = 'on';
  hub.answer('get', '/tags', () => ({ items: tags }));
  hub.answer('post', '/tags', ({ body }: FakeRequest): NewTag => {
    const tag = { ...desk, ...(body as Partial<Tag>), id: 'new-tag' };
    tags = [tag];
    return { tag, code };
  });
  hub.answer('delete', '/tags/{tagId}', () => {
    tags = [];
    return undefined;
  });
  hub.answer('get', '/devices', () => ({
    items: [
      createDevice({ id: 'desk', os: 'linux' }),
      createDevice({ id: 'attic', os: 'windows' }),
      createDevice({ id: 'server', os: 'linux', hostsHub: true }),
      createDevice({ id: 'phone', os: 'android' }),
    ],
  }));
  hub.answer('get', '/jobs', () => ({ items: [createJob({ id: 'report', name: 'Report' })] }));
});

afterEach(() => jest.useRealTimers());

async function openNew() {
  renderWithHub(hub, <TagsScreen />);
  await screen.findByText('No tags yet');
  press('New tag');
  await screen.findByRole('radio', { name: 'desk' });
}

async function make() {
  press('Continue');
  await waitFor(() => expect(phone.stickerCalls).toContain(`write ${code}`));
}

test('a list says what each tag does, and what is gone', async () => {
  const { targetName: _, ...gone } = { ...desk, id: 'old-tag', name: 'Old' };
  const door: Tag = {
    ...desk,
    id: 'door',
    name: 'Door',
    action: { kind: 'start-rules' },
    targetName: 'its rules',
  };
  tags = [
    { ...desk, lastTappedAt: new Date(Date.now() - 3 * 3_600_000).toISOString() },
    gone,
    door,
  ];
  renderWithHub(hub, <TagsScreen />);
  expect(await screen.findByText('Wakes desk · tapped 3 h ago')).toBeOnTheScreen();
  expect(screen.getByText('Its computer was removed')).toBeOnTheScreen();
  expect(screen.getByText('never tapped')).toBeOnTheScreen();
  expect(screen.getByText('Starts its rules · never tapped')).toBeOnTheScreen();
});

test('makes a rule of a tag', async () => {
  tags = [desk];
  renderWithHub(hub, <TagsScreen />);
  await screen.findByText('Wake desk');
  fireEvent(button(/^Wake desk/), 'accessibilityAction', { nativeEvent: { actionName: 'rule' } });
  expect(await screen.findByRole('radio', { name: 'An NFC tag is tapped' })).toBeChecked();
  expect(screen.getByRole('radio', { name: 'Wake desk' })).toBeChecked();
});

test('a hub without tags asks for an update', async () => {
  hub.fail('get', '/tags', 404);
  renderWithHub(hub, <TagsScreen />);
  expect(await screen.findByText('The hub needs an update')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'New tag' })).toBeNull();
});

test('a phone with NFC turned off says so until it is on', async () => {
  phone.nfc = 'off';
  renderWithHub(hub, <TagsScreen />);
  await screen.findByText('NFC is off');
  press(/^NFC is off/);
  expect(phone.calls).toContain('nfc settings');
  phone.nfc = 'on';
  await act(() => jest.advanceTimersByTimeAsync(4_000));
  await waitFor(() => expect(screen.queryByText('NFC is off')).not.toBeOnTheScreen());
});

test('a new tag wakes a computer and is kept when its sticker is written', async () => {
  phone.sticker = ['moved', 'done'];
  await openNew();
  expect(screen.queryByRole('radio', { name: 'server' })).toBeNull();
  expect(screen.queryByRole('radio', { name: 'phone' })).toBeNull();
  choose(/^attic/);
  await make();
  expect(await screen.findByText('The tag is ready')).toBeOnTheScreen();
  expect(bodies('POST')).toEqual([
    { name: 'Wake attic', action: { kind: 'wake', deviceId: 'attic' } },
  ]);
  press('Done');
  await sheetToClose('The tag is ready');
  expect(hub.countOf('delete', '/tags/{tagId}')).toBe(0);
});

test('a sticker is waited for again when NFC comes on, and not once it is written', async () => {
  phone.nfc = 'off';
  await openNew();
  await make();
  const seconds = () => act(() => jest.advanceTimersByTimeAsync(4_000));
  await seconds();
  expect(phone.stickerCalls).toEqual([`write ${code}`]);

  phone.sticker = ['done'];
  phone.nfc = 'on';
  await seconds();
  expect(await screen.findByText('The tag is ready')).toBeOnTheScreen();
  expect(phone.stickerCalls).toEqual([`write ${code}`, `write ${code}`]);

  phone.nfc = 'off';
  await seconds();
  phone.nfc = 'on';
  await seconds();
  expect(phone.stickerCalls).toEqual([`write ${code}`, `write ${code}`]);
});

test('a new tag runs a job under the name that was typed', async () => {
  phone.sticker = ['done'];
  await openNew();
  choose('Run a job');
  await screen.findByRole('radio', { name: /^Report/ });
  fireEvent.changeText(screen.getByLabelText('Name'), ' Morning ');
  await make();
  expect(bodies('POST')).toEqual([
    { name: 'Morning', action: { kind: 'run-job', jobId: 'report' } },
  ]);
});

test('a new tag only starts rules', async () => {
  phone.sticker = ['done'];
  await openNew();
  choose('Only start rules');
  expect(screen.queryByRole('radio', { name: 'desk' })).toBeNull();
  fireEvent.changeText(screen.getByLabelText('Name'), 'Door');
  await make();
  expect(bodies('POST')).toEqual([{ name: 'Door', action: { kind: 'start-rules' } }]);
});

test('a sticker in use is only written over after a yes', async () => {
  phone.sticker = ['holds-other', 'done'];
  await openNew();
  await make();
  expect(await screen.findByText('This sticker is in use')).toBeOnTheScreen();
  expect(phone.stickerCalls).toEqual([`write ${code}`]);
  press('Write over it');
  expect(await screen.findByText('The tag is ready')).toBeOnTheScreen();
  expect(phone.stickerCalls.slice(0, 2)).toEqual([`write ${code}`, `write ${code} over it`]);
});

test('a tag without a sticker is taken back', async () => {
  phone.sticker = ['too-small'];
  await openNew();
  await make();
  expect(await screen.findByRole('alert')).toHaveTextContent(/too small/);
  press('Cancel');
  await sheetToClose('Hold the phone on the sticker');
  await waitFor(() => expect(hub.countOf('delete', '/tags/{tagId}')).toBe(1));
  expect(hub.guards.take()).toEqual(['DELETE /tags/{tagId} was sent without its undo']);
  expect(phone.stickerCalls.at(-1)).toBe('stop');
});

test('a deleted tag can be brought back, and is gone after that time', async () => {
  tags = [desk];
  renderWithHub(hub, <TagsScreen />);
  const remove = async () => {
    fireEvent(await screen.findByRole('button', { name: /^Wake desk/ }), 'longPress');
    fireEvent.press(await screen.findByRole('button', { name: 'Delete' }));
    await screen.findByText('Wake desk deleted');
  };
  await remove();
  expect(screen.queryByText('Wake desk')).toBeNull();
  await undoRemoval();
  expect(screen.getByText('Wake desk')).toBeOnTheScreen();
  expect(tags).toEqual([desk]);
  await remove();
  await untilRemoved();
  expect(await screen.findByText('No tags yet')).toBeOnTheScreen();
  expect(tags).toEqual([]);
});

test('what a tag does is changed without its sticker', async () => {
  tags = [desk];
  hub.answer('patch', '/tags/{tagId}', ({ body }) => ({ ...desk, ...(body as Partial<Tag>) }));
  renderWithHub(hub, <TagsScreen />);
  await screen.findByText('Wake desk');
  act(() => void SheetManager.show('tag-sheet', { payload: { tag: desk } }));
  await screen.findByText('Edit tag');
  choose('Run a job');
  await screen.findByRole('radio', { name: /^Report/ });
  press('Save');
  await sheetToClose('Edit tag');
  expect(bodies('PATCH')).toEqual([
    { name: 'Wake desk', action: { kind: 'run-job', jobId: 'report' } },
  ]);
  expect(phone.stickerCalls).toEqual([]);
});
