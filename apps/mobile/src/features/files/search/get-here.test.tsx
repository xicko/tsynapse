import type { FileRequest, FoundFile } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { computer, installFakeAgents } from '@/features/agents/testing/fake-agents';

const agents = installFakeAgents();
const { hub, known } = agents;

const path = '/home/me/plan.txt';
const plan: FoundFile = { path, name: 'plan.txt', folder: '/home/me', isFolder: false };
const promised: FileRequest = { name: 'plan.txt', sizeBytes: 12, sent: true, recipientId: 'me' };

const asked = () => hub.requests.filter(({ path: to }) => to === '/file-requests');
const press = (name: string | RegExp) => fireEvent.press(screen.getByRole('button', { name }));

async function openSheet({ deviceId = 'me', file = plan } = {}) {
  hub.answer('get', '/me', {
    deviceId,
    deviceName: deviceId,
    displayName: 'Me',
    login: 'me@example.com',
    hubId: 'hub',
  });
  hub.answer('get', '/file-search', { items: [file], source: 'locate', complete: true });
  await agents.open('/find?q=plan');
  fireEvent.press(await screen.findByRole('button', { name: /^plan/ }));
  await screen.findByTestId('found-file-sheet');
}

beforeEach(() => {
  known.nodes = [computer('desk', { capabilities: ['terminal'] })];
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/terminals', { items: [] });
});

test.each([
  ['a device that receives files', promised, 'It arrives here by itself.'],
  ['another one', { ...promised, recipientId: undefined }, /^This device does not receive files/],
])('a file comes to %s', async (_, answer, says) => {
  hub.answer('post', '/file-requests', answer);
  await openSheet();
  press('Get it here');
  expect(await screen.findByText('desk sends “plan.txt”')).toBeOnTheScreen();
  expect(screen.getByText(says)).toBeOnTheScreen();
  expect(asked().map(({ body }) => body)).toEqual([
    { nodeId: 'desk', path, largestBytes: 1_000_000_000 },
  ]);
});

test('a file above 1 GB comes only after a yes to its size', async () => {
  hub.answer('post', '/file-requests', ({ body }) => ({
    ...promised,
    sizeBytes: 21_500_000_000,
    sent: !(body as { largestBytes?: number }).largestBytes,
  }));
  await openSheet();
  press('Get it here');
  expect(await screen.findByText(/^It has 21\.5 GB/)).toBeOnTheScreen();
  expect(asked()).toHaveLength(1);
  press('Get it here');
  expect(await screen.findByText('desk sends “plan.txt”')).toBeOnTheScreen();
  expect(asked().at(-1)?.body).toEqual({ nodeId: 'desk', path });
});

test('a file that cannot come says why', async () => {
  hub.fail('post', '/file-requests', 404, { detail: 'the file is no longer there' });
  await openSheet();
  press('Get it here');
  expect(await screen.findByText('Could not get “plan.txt”')).toBeOnTheScreen();
  expect(screen.getByText('The file is no longer there.')).toBeOnTheScreen();
});

test.each([
  ['a folder', { file: { ...plan, isFolder: true } }],
  ['a file of this computer', { deviceId: 'desk' }],
])('nothing is offered for %s', async (_, sheet) => {
  await openSheet(sheet);
  await waitFor(() => expect(hub.countOf('get', '/me')).toBeGreaterThan(0));
  expect(await screen.findByRole('button', { name: 'Copy the path' })).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Get it here' })).not.toBeOnTheScreen();
});
