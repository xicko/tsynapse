import type { Node } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { SheetManager } from '@tsynapse/ui/sheets';
import * as picker from 'expo-document-picker';
import type { DocumentPickerResult } from 'expo-document-picker';

import { installFakeHub, problem } from '@/testing/fake-hub';
import { createDevice } from '@/testing/device-fixture';
import { createGate } from '@/testing/gate';
import { renderWithHub } from '@/testing/render-with-hub';

import { FilesScreen } from './files-screen';
import { rememberTarget } from './last-target';
import * as sending from './send-files';
import { contentOf } from './testing/content';
import { resetFileSystem } from './testing/engine-harness';
import { FakeComputer } from './testing/fake-computer';
import { FakeFiles } from './testing/fake-files';
import { nextPick } from './testing/fake-picker';
import { openTab } from './testing/open-tab';

jest.mock('expo-document-picker', () => jest.requireActual<object>('./testing/fake-picker'));
jest.mock('./on-device/native-digest', () => jest.requireActual<object>('./testing/fake-digest'));

const hub = installFakeHub();
let files: FakeFiles;
let computer: FakeComputer;

function nodeOf(id: string, changes: Partial<Node> = {}): Node {
  return {
    id,
    name: `${id}.example.test`,
    displayName: id,
    os: 'linux',
    arch: 'amd64',
    version: '1',
    connected: true,
    connectedAt: '2026-01-02T03:04:05Z',
    capabilities: ['files'],
    withheldCapabilities: [],
    ...changes,
  };
}

beforeEach(() => {
  jest.useFakeTimers();
  resetFileSystem();
  files = new FakeFiles(hub);
  computer = new FakeComputer(hub);
  hub.answer('get', '/me', {
    login: 'someone@example.com',
    displayName: 'Someone',
    deviceId: 'phone',
    deviceName: 'phone.example.test',
    hubId: '0198c1a2-0000-7000-8000-0000000000a1',
  });
  hub.answer('get', '/devices', { items: [createDevice({ id: 'desk' })] });
  hub.answer('get', '/nodes', {
    items: [
      nodeOf('desk'),
      nodeOf('attic', { connected: false }),
      nodeOf('server', { capabilities: ['wake'] }),
      nodeOf('phone'),
    ],
  });
});

afterEach(() => jest.useRealTimers());

const press = (name: string | RegExp) => fireEvent.press(screen.getByRole('button', { name }));
const names = () =>
  within(screen.getByLabelText('Send to'))
    .getAllByRole('radio')
    .map(({ props }) => props['aria-label'] as string);
const choose = (name: string) => fireEvent.press(screen.getByRole('radio', { name }));

async function openWith(name: string, content = contentOf(100)) {
  renderWithHub(hub, <FilesScreen />);
  await screen.findByText('No files yet');
  press('Upload files');
  await screen.findByText('Choose files');
  nextPick(name, content);
  press('Choose files');
  await screen.findByText(name);
}

test('offers every other computer that receives files', async () => {
  await openWith('film.mp4');
  expect(await screen.findByLabelText('Send to')).toBeOnTheScreen();
  expect(screen.getByRole('radio', { name: 'Every device' })).toBeChecked();
  expect(screen.getByRole('radio', { name: 'desk' })).not.toBeChecked();
  expect(screen.getByRole('radio', { name: 'attic' })).toBeOnTheScreen();
  expect(screen.queryByRole('radio', { name: 'server' })).toBeNull();
  expect(screen.queryByRole('radio', { name: 'phone' })).toBeNull();
});

test('is not there when no computer receives files', async () => {
  hub.answer('get', '/nodes', { items: [nodeOf('phone'), nodeOf('server', { capabilities: [] })] });
  await openWith('film.mp4');
  await waitFor(() => expect(hub.countOf('get', '/nodes')).toBe(1));
  expect(screen.getByLabelText('Delete from the hub after')).toBeOnTheScreen();
  expect(screen.queryByLabelText('Send to')).toBeNull();
});

test('sends straight to the chosen computer, and says so until somebody looked', async () => {
  files.availableBytes = 10;
  await openWith('film.mp4');
  expect(await screen.findByText(/and the hub has 10 B free/)).toBeOnTheScreen();
  await screen.findByLabelText('Send to');
  choose('desk');
  expect(
    screen.getByText('It goes straight to desk, or through the hub if that fails.'),
  ).toBeOnTheScreen();
  expect(screen.queryByRole('alert')).toBeNull();
  expect(
    screen.getByLabelText('If it goes through the hub, delete it there after'),
  ).toBeOnTheScreen();
  press('Send');
  await openTab('Sent');
  expect(await screen.findByText('Arrived on desk. It went straight there.')).toBeOnTheScreen();
  expect(screen.getByText('Sent straight to desk')).toBeOnTheScreen();
  expect(computer.stored).toHaveLength(1);
  expect(files.uploads.size).toBe(0);
  await openTab('Files');
  await openTab('Sent');
  expect(await screen.findByText('Nothing was sent')).toBeOnTheScreen();
});

test('chooses the computer that got the last file, and puts it first', async () => {
  await openWith('film.mp4');
  await screen.findByLabelText('Send to');
  choose('attic');
  press('Send');
  await waitFor(() => expect(screen.queryByLabelText('Send to')).not.toBeOnTheScreen());
  press('Upload files');
  nextPick('photo.jpg', contentOf(100));
  press(/^Choose files/);
  await screen.findByText('photo.jpg');
  expect(screen.getByRole('radio', { name: 'attic' })).toBeChecked();
  expect(names()).toEqual(['attic', 'Every device', 'desk']);
  choose('desk');
  expect(names()).toEqual(['attic', 'Every device', 'desk']);
});

test('a computer in use stands first, and the last target stays chosen', async () => {
  const inUseSince = '2026-01-02T03:04:05Z';
  rememberTarget(hub.url, { id: 'attic', name: 'attic' });
  hub.answer('get', '/devices', {
    items: [createDevice({ id: 'attic' }), createDevice({ id: 'desk', inUseSince })],
  });
  await openWith('film.mp4');
  await screen.findByRole('radio', { name: 'desk · In use now' });
  expect(names()).toEqual(['desk · In use now', 'attic', 'Every device']);
  expect(screen.getByRole('radio', { name: 'attic' })).toBeChecked();
});

describe('while the list of devices is still loading', () => {
  const targetOf = () => files.onlyUpload().wanted.recipientId;

  test('the file waits for it, and goes to every device only when that was chosen', async () => {
    const gate = createGate();
    hub.answer('get', '/nodes', async () => {
      await gate.pass();
      return { items: [nodeOf('desk')] };
    });
    await openWith('film.mp4');
    expect(screen.getByText('Looking for your other devices…')).toBeOnTheScreen();
    expect(screen.getByRole('radio', { name: 'Every device' })).not.toBeChecked();
    expect(screen.getByRole('button', { name: 'Upload' })).toBeDisabled();
    choose('Every device');
    expect(screen.getByRole('button', { name: 'Upload' })).toBeEnabled();
    press('Upload');
    await screen.findByText('File uploaded');
    expect(targetOf()).toBeUndefined();
    gate.open();
  });

  test('the last target is there at once, and the file goes to it', async () => {
    const gate = createGate();
    rememberTarget(hub.url, { id: 'pixel', name: 'Pixel', way: 'hub' });
    hub.answer('get', '/devices', async () => {
      await gate.pass();
      return { items: [] };
    });
    await openWith('film.mp4');
    expect(screen.getByRole('radio', { name: 'Pixel' })).toBeChecked();
    press('Send');
    await waitFor(() => expect(files.uploads.size).toBe(1));
    expect(targetOf()).toBe('pixel');
    gate.open();
  });

  test('a list that cannot be loaded does not hold back a file for ever', async () => {
    hub.fail('get', '/nodes', 500);
    await openWith('film.mp4');
    await waitFor(() => expect(screen.getByRole('button', { name: 'Upload' })).toBeEnabled());
  });
});

test('a phone that fetches files can be chosen like a computer', async () => {
  const facts = { kind: 'phone', model: '', system: '', chosenName: '', appVersion: '' } as const;
  const fetching = { ...facts, receivesFiles: true, reportedAt: '2026-01-02T03:04:05Z' };
  hub.answer('get', '/devices', {
    items: [
      createDevice({ id: 'desk', displayName: 'desk' }),
      createDevice({ id: 'pixel', displayName: 'pixel', facts: fetching }),
      createDevice({ id: 'tablet', displayName: 'tablet', online: false, facts: fetching }),
      createDevice({
        id: 'old phone',
        displayName: 'old phone',
        facts: { ...fetching, receivesFiles: false },
      }),
      createDevice({ id: 'phone', displayName: 'phone', facts: fetching }),
    ],
  });
  await openWith('film.mp4');
  await screen.findByRole('radio', { name: 'pixel' });
  expect(screen.queryByRole('radio', { name: 'old phone' })).toBeNull();
  expect(screen.queryByRole('radio', { name: 'phone' })).toBeNull();
  choose('tablet');
  expect(
    screen.getByText(/^tablet is not connected\. The hub keeps the file for it/),
  ).toBeOnTheScreen();
  choose('pixel');
  expect(screen.getByText('pixel fetches it from the hub by itself.')).toBeOnTheScreen();
  press('Send');
  await openTab('Sent');
  expect(await screen.findByText('On the hub. pixel takes it from there.')).toBeOnTheScreen();
  expect(files.onlyUpload().wanted.recipientId).toBe('pixel');
  expect(computer.keys).toHaveLength(0);
});

test('says when the file had to take the hub', async () => {
  computer.beforeIntroduction = () => problem(503);
  await openWith('film.mp4');
  await screen.findByLabelText('Send to');
  choose('desk');
  press('Send');
  await openTab('Sent');
  expect(await screen.findByText(/^On the hub, because desk could not be/)).toBeOnTheScreen();
  expect(screen.getByText('Uploaded for desk')).toBeOnTheScreen();
  expect(files.onlyUpload().wanted.recipientId).toBe('desk');
});

test('says that a computer is away, and checks the room on the hub for it', async () => {
  files.availableBytes = 10;
  await openWith('film.mp4');
  await screen.findByLabelText('Send to');
  choose('attic');
  const kept = 'attic is not connected. The hub keeps the file for it until it is back';
  const longest = 'for at most 30 days';
  expect(screen.getByText(`${kept}, ${longest}, and then for 3 days more.`)).toBeOnTheScreen();
  expect(
    screen.getByLabelText('When attic has it, delete it from the hub after'),
  ).toBeOnTheScreen();
  choose('1 hour');
  expect(screen.getByText(`${kept}, ${longest}, and then for 1 hour more.`)).toBeOnTheScreen();
  choose('Never');
  expect(screen.getByText(`${kept}.`)).toBeOnTheScreen();
  expect(screen.getByText(/and the hub has 10 B free/)).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Send' })).toBeDisabled();
});

test('does not promise more than an older hub keeps', async () => {
  files.undeliveredSeconds = undefined;
  await openWith('film.mp4');
  await screen.findByLabelText('Send to');
  choose('attic');
  expect(
    screen.getByText(
      'attic is not connected. The hub keeps the file for it until it is back, for at most 3 days.',
    ),
  ).toBeOnTheScreen();
  expect(screen.getByLabelText('Delete from the hub after')).toBeOnTheScreen();
});

const card = {
  macAddress: '00:00:5e:00:53:01',
  medium: 'wired',
  source: 'computer',
  lastSeenAt: '2026-01-02T03:04:05Z',
} as const;

function answerDevices(changes: Parameters<typeof createDevice>[0] = {}) {
  hub.answer('get', '/devices', {
    items: [
      createDevice({ id: 'desk', networkCards: [card] }),
      createDevice({ id: 'attic', online: false, networkCards: [card], ...changes }),
    ],
  });
}

test('wakes a computer that is off and sends once it is there', async () => {
  answerDevices();
  hub.respond('post', '/devices/{deviceId}/wake', () => new Response(null, { status: 202 }));
  await openWith('film.mp4');
  await screen.findByLabelText('Send to');
  choose('desk');
  expect(screen.queryByRole('button', { name: /^Wake/ })).toBeNull();
  choose('attic');
  press('Wake attic and send');
  expect(await screen.findByRole('button', { name: 'Waking attic…' })).toBeBusy();
  expect(screen.getByRole('button', { name: 'Send' })).toBeEnabled();
  expect(hub.countOf('post', '/devices/{deviceId}/wake')).toBe(1);
  expect(hub.countOf('post', '/upload-introductions')).toBe(0);

  answerDevices({ online: true });
  hub.answer('get', '/nodes', { items: [nodeOf('desk'), nodeOf('attic'), nodeOf('phone')] });
  await openTab('Sent');
  expect(await screen.findByText('Arrived on attic. It went straight there.')).toBeOnTheScreen();
  expect(hub.countOf('post', '/upload-introductions')).toBe(1);
  expect(hub.countOf('post', '/devices/{deviceId}/wake')).toBe(1);
});

test('"Send" during the wait sends once, also when the computer comes right after it', async () => {
  answerDevices();
  hub.respond('post', '/devices/{deviceId}/wake', () => new Response(null, { status: 202 }));
  await openWith('film.mp4');
  await screen.findByLabelText('Send to');
  await hub.connect();
  choose('attic');
  press('Wake attic and send');
  await screen.findByRole('button', { name: 'Waking attic…' });
  const sends = jest.spyOn(sending, 'sendFiles');
  answerDevices({ online: true });
  hub.answer('get', '/nodes', { items: [nodeOf('desk'), nodeOf('attic'), nodeOf('phone')] });
  jest.spyOn(SheetManager, 'hide').mockResolvedValueOnce(undefined);
  press('Send');
  hub.publish({ type: 'node.updated', data: { nodeId: 'attic' } });
  await act(() => jest.advanceTimersByTimeAsync(5_000));
  expect(sends).toHaveBeenCalledTimes(1);
});

test('nothing goes while more files are being chosen, and a closed chooser lets it go on', async () => {
  answerDevices();
  hub.respond('post', '/devices/{deviceId}/wake', () => new Response(null, { status: 202 }));
  await openWith('film.mp4');
  await screen.findByLabelText('Send to');
  choose('attic');
  press('Wake attic and send');
  await screen.findByRole('button', { name: 'Waking attic…' });
  const chooser = Promise.withResolvers<DocumentPickerResult>();
  jest.spyOn(picker, 'getDocumentAsync').mockReturnValueOnce(chooser.promise);
  press('Choose more files');
  answerDevices({ online: true });
  hub.answer('get', '/nodes', { items: [nodeOf('desk'), nodeOf('attic'), nodeOf('phone')] });
  await act(() => jest.advanceTimersByTimeAsync(20_000));
  expect(hub.countOf('post', '/upload-introductions')).toBe(0);
  chooser.resolve({ canceled: true, assets: null });
  await openTab('Sent');
  expect(await screen.findByText('Arrived on attic. It went straight there.')).toBeOnTheScreen();
});

test('another recipient ends the wait, and nothing is sent by itself', async () => {
  answerDevices();
  hub.respond('post', '/devices/{deviceId}/wake', () => new Response(null, { status: 202 }));
  await openWith('film.mp4');
  await screen.findByLabelText('Send to');
  choose('attic');
  press('Wake attic and send');
  await screen.findByRole('button', { name: 'Waking attic…' });
  choose('desk');
  expect(await screen.findByText(/^You changed something/)).toBeOnTheScreen();
  expect(hub.countOf('post', '/upload-introductions')).toBe(0);
});

test('the computer of the hub is not offered for waking', async () => {
  answerDevices({ hostsHub: true });
  await openWith('film.mp4');
  await screen.findByLabelText('Send to');
  choose('attic');
  expect(await screen.findByText(/^attic is not connected/)).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^Wake/ })).toBeNull();
});

describe('a file for one computer', () => {
  const recipientId = 'desk';

  test.each([
    ['waiting', {}, 'desk takes it as soon as it is connected.'],
    [
      'not taken yet',
      { deliveryProblem: 'it has no space for this file' },
      'desk could not take it: it has no space for this file. The hub keeps it for that device.',
    ],
    ['delivered', { deliveredAt: '2026-01-02T03:04:05Z' }, /^desk has it since /],
  ])('is shown as %s', async (state, details, explanation) => {
    files.store('film.mp4', contentOf(100), { recipientId, ...details });
    renderWithHub(hub, <FilesScreen />);
    fireEvent.press(await screen.findByRole('button', { name: new RegExp(`For desk, ${state}$`) }));
    expect(await screen.findByText(explanation)).toBeOnTheScreen();
  });

  test('changes on the screen when the computer took it', async () => {
    const file = files.store('film.mp4', contentOf(100), { recipientId });
    renderWithHub(hub, <FilesScreen />);
    await screen.findByText(/ · For desk, waiting$/);
    await hub.connect();
    files.files.set(file.id, { ...file, deliveredAt: '2026-01-02T03:04:05Z' });
    hub.publish({ type: 'file.updated', data: { fileId: file.id } });
    expect(await screen.findByText(/ · For desk, delivered$/)).toBeOnTheScreen();
  });
});
