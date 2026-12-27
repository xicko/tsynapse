import type { Node, NotBackThing } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { NotBackSection } from './not-back-section';

jest.mock('../history/use-looks', () => ({ useLooks: () => true }));

const hub = installFakeHub();
const desk = createDevice({ id: 'desk', os: 'linux' });
const node: Node = {
  id: 'desk',
  name: 'desk.example.test',
  displayName: 'Desk',
  version: '1',
  os: 'linux',
  arch: 'amd64',
  capabilities: ['terminal'],
  withheldCapabilities: [],
  connected: true,
  connectedAt: '2026-01-02T03:04:05Z',
};
const route = '/devices/{deviceId}/not-back';
const work: NotBackThing = {
  id: 'tmux:work',
  kind: 'tmux',
  name: 'work',
  windows: ['edit', 'logs'],
  canStart: true,
};
const web: NotBackThing = {
  id: 'port:3000',
  kind: 'port',
  name: 'web',
  port: 3000,
  windows: [],
  canStart: false,
};

function openWith(...items: readonly NotBackThing[]) {
  let missing = items;
  const chosen: unknown[] = [];
  const take = (way: string) => (request: { readonly body: unknown }) => {
    const { id } = request.body as { readonly id: string };
    chosen.push(`${way} ${id}`);
    missing = missing.filter((one) => one.id !== id);
    return undefined;
  };
  hub.answer('get', '/devices', { items: [desk] });
  hub.answer('get', '/nodes', { items: [node] });
  hub.answer('get', route, () => ({ restartedAt: '2026-12-26T12:00:00Z', items: missing }));
  hub.answer('post', `${route}/start`, take('start'));
  hub.answer('post', `${route}/leave`, take('leave'));
  renderWithHub(hub, <NotBackSection device={desk} now={Date.now()} />);
  return chosen;
}

const press = async (name: string | RegExp) =>
  fireEvent.press(await screen.findByRole('button', { name }));

test('starts what can start, leaves off the rest, and then says nothing', async () => {
  const chosen = openWith(work, web);
  expect(await screen.findByText('tmux session, 2 windows')).toBeOnTheScreen();
  expect(screen.getByText('Used port 3000')).toBeOnTheScreen();
  await press(/^work/);
  await press('Start');
  await waitFor(() => expect(screen.queryByText('work')).not.toBeOnTheScreen());
  await press(/^web/);
  await press('Leave off');
  await waitFor(() => expect(screen.queryByText('Did not start again')).not.toBeOnTheScreen());
  expect(chosen).toEqual(['start tmux:work', 'leave port:3000']);
});
