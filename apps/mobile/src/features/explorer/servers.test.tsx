import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import type { ExplorerPlace } from '@tsynapse/api';

import { computer } from '@/features/agents/testing/fake-agents';
import { installFakeHub, json } from '@/testing/fake-hub';
import { resetPhone } from '@/testing/fake-phone';
import { openApp } from '@/testing/open-app';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const nas: ExplorerPlace = {
  id: 'server:1',
  kind: 'server',
  server: 'sftp',
  name: 'nas',
  state: 'ready',
  can: [],
  address: { host: 'nas', login: 'ada', isEncrypted: true },
};
const laptop = { ...computer('laptop'), capabilities: ['explorer', 'terminal'] };

const fingerprint = 'SHA256:made-up';
const inNas = '/storage/browse?on=laptop&place=server:1';
const row = (name: string | RegExp) => screen.findByRole('button', { name });
const press = async (name: string | RegExp) => fireEvent.press(await row(name));
const type = (label: string, text: string) =>
  fireEvent.changeText(screen.getByLabelText(label), text);
const sent = (method: string, path: string) =>
  hub.requests.filter((request) => request.method === method && request.path === path);
const refusal = (code: string, detail: string) => ({
  type: `urn:tsynapse:explorer:${code}`,
  detail,
});

function offer(place: ExplorerPlace) {
  hub.answer('get', '/explorer/places', { items: [place] });
}

beforeEach(() => {
  resetPhone();
  hub.answer('get', '/devices', { items: [] });
  hub.respond('GET', '/nodes', () => json(200, { items: [laptop] }));
  hub.answer('get', '/agent-approvals', { items: [] });
  hub.answer('get', '/explorer/jobs', { items: [] });
  hub.answer('get', '/explorer/entries', {
    items: [{ name: 'photos', kind: 'folder' }],
    total: 1,
    mark: 'as-it-is',
    canWrite: false,
  });
  offer(nas);
});

test('a new server is added after its key was compared, and a wrong password can be typed again', async () => {
  await openApp(hub, '/storage?tab=browse');
  await press('Add a server');
  await press('Add');
  expect(await screen.findByText('Enter an address.')).toBeOnTheScreen();
  type('Address', 'sftp://ada@nas/srv');
  type('Password', 'wrong');
  hub.fail('post', '/explorer/servers', 502, refusal('changed-key', 'not known yet'));
  hub.answer('post', '/explorer/server-checks', { state: 'unknown_key', fingerprint });
  await press('Add');
  expect(await screen.findByText(fingerprint)).toBeOnTheScreen();

  hub.fail('post', '/explorer/servers', 502, refusal('login', 'the server refuses it'));
  await press('Trust this key');
  expect(await screen.findByText('The server refuses it.')).toBeOnTheScreen();
  type('Password', 'right');
  hub.answer('post', '/explorer/servers', nas);
  await press('Add');
  expect(await screen.findByText('Server added')).toBeOnTheScreen();
  expect(sent('POST', '/explorer/servers').map(({ body }) => body)).toEqual([
    {
      deviceId: 'laptop',
      server: 'sftp',
      host: 'nas',
      login: 'ada',
      folder: '/srv',
      password: 'wrong',
    },
    expect.objectContaining({ password: 'wrong', trustFingerprint: fingerprint }),
    expect.objectContaining({ password: 'right', trustFingerprint: fingerprint }),
  ]);
});

test('a wrong password is tried once, and a new one opens the folder', async () => {
  hub.fail('get', '/explorer/entries', 502, refusal('login', 'the server refuses it'));
  await openApp(hub, inNas);
  offer({ ...nas, state: 'login', reason: 'the server refuses it' });
  await press('Enter the password');
  expect(sent('GET', '/explorer/entries')).toHaveLength(1);
  type('Password', 'right');
  hub.answer('patch', '/explorer/servers/{placeId}', nas);
  hub.answer('get', '/explorer/entries', {
    items: [{ name: 'photos', kind: 'folder' }],
    total: 1,
    mark: 'as-it-is',
    canWrite: false,
  });
  offer(nas);
  await press('Save');
  expect(await row('photos')).toBeOnTheScreen();
  expect(sent('PATCH', '/explorer/servers/server%3A1').map(({ body }) => body)).toEqual([
    {
      server: 'sftp',
      host: 'nas',
      port: 0,
      login: 'ada',
      folder: '',
      name: 'nas',
      password: 'right',
    },
  ]);
});

test('a server with another key stays closed until the new one is trusted', async () => {
  hub.fail('get', '/explorer/entries', 502, refusal('changed-key', 'it shows another key'));
  offer({ ...nas, state: 'changed_key' });
  hub.answer('post', '/explorer/server-checks', {
    state: 'changed_key',
    reason: 'it shows another key',
    fingerprint,
  });
  hub.answer('patch', '/explorer/servers/{placeId}', nas);
  await openApp(hub, inNas);
  await press('Compare the key');
  expect(await screen.findByText(fingerprint)).toBeOnTheScreen();
  expect(sent('PATCH', '/explorer/servers/server%3A1')).toEqual([]);
  hub.fail('patch', '/explorer/servers/{placeId}', 502, refusal('login', 'type it again'));
  await press('Trust this key');
  expect(await screen.findByText('Type it again.')).toBeOnTheScreen();
  type('Password', 'right');
  hub.answer('patch', '/explorer/servers/{placeId}', nas);
  await press('Trust this key');
  expect(await screen.findByText('Key trusted')).toBeOnTheScreen();
  expect(sent('PATCH', '/explorer/servers/server%3A1').map(({ body }) => body)).toEqual([
    { trustFingerprint: fingerprint },
    { trustFingerprint: fingerprint, password: 'right' },
  ]);
});

test('a server that did not answer is asked again', async () => {
  offer({ ...nas, state: 'unreachable' });
  await openApp(hub, inNas);
  expect(await row('photos')).toBeOnTheScreen();
  await waitFor(() => expect(sent('GET', '/explorer/places').length).toBeGreaterThan(1));
});

test('a server is removed only after a question', async () => {
  await openApp(hub, '/storage?tab=browse');
  fireEvent(await row(/^nas/), 'longPress');
  await press('Remove');
  expect(await screen.findByText('Remove nas?')).toBeOnTheScreen();
  expect(sent('DELETE', '/explorer/servers/server%3A1')).toEqual([]);
  hub.answer('delete', '/explorer/servers/{placeId}', undefined);
  const sure = screen.getAllByRole('button', { name: 'Remove' }).at(-1);
  act(() => {
    if (sure) fireEvent.press(sure);
  });
  expect(await screen.findByText('nas removed')).toBeOnTheScreen();
});

test('a file on a server offers no terminal, since its folder is not on the computer', async () => {
  const letter = { name: 'letter.docx', kind: 'file', sizeBytes: 5 } as const;
  hub.answer('get', '/explorer/entries', {
    items: [letter],
    total: 1,
    mark: 'as-it-is',
    canWrite: false,
  });
  hub.answer('get', '/explorer/entry', { ...letter, folder: '/srv' });
  await openApp(hub, inNas);
  await press(/^letter/);
  expect(await row('Copy the path')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Open a terminal here' })).not.toBeOnTheScreen();
});

test('a WebDAV server is changed, and says what goes over the network in plain', async () => {
  const address = { host: 'cloud', login: 'ada', isEncrypted: true };
  offer({ ...nas, server: 'webdav', name: 'cloud', address });
  await openApp(hub, '/storage?tab=browse');
  fireEvent(await row(/^cloud/), 'longPress');
  await press('Change');
  expect(await screen.findByDisplayValue('ada')).toBeOnTheScreen();
  type('Address', 'http://cloud.example/dav');
  expect(await screen.findByText('Others can read the password and files.')).toBeOnTheScreen();
  type('Password', 'right');
  hub.answer('patch', '/explorer/servers/{placeId}', nas);
  await press('Save');
  expect(await screen.findByText('Server changed')).toBeOnTheScreen();
  expect(sent('PATCH', '/explorer/servers/server%3A1').map(({ body }) => body)).toEqual([
    {
      server: 'webdav',
      host: 'cloud.example',
      port: 0,
      login: 'ada',
      folder: '/dav',
      name: 'cloud',
      password: 'right',
      isEncrypted: false,
    },
  ]);
});
