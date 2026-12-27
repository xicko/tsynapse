import type { AgentMorning, Settings } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeAgents } from '@/features/agents/testing/fake-agents';
import { chooseInPicker } from '@/testing/choose-in-picker';

const agents = installFakeAgents();
const { hub } = agents;
const settings: Settings = {
  alertsEnabled: true,
  wakeEnabled: true,
  morningAt: '07:30',
  timeZone: 'Asia/Tokyo',
  updatedAt: '2026-01-02T03:04:05Z',
};
let saved = settings;

const changes = () =>
  hub.requests
    .filter(({ method }) => method === 'PATCH')
    .map(({ body }) => body as object)
    .filter((body) => !('timeZone' in body));

beforeEach(() => {
  saved = settings;
  hub.answer('get', '/settings', () => saved);
  hub.answer('patch', '/settings', ({ body }) => (saved = { ...saved, ...(body as object) }));
});

test('the settings lead to the messages, and from there to what ran by itself', async () => {
  const nothing: AgentMorning = {
    since: settings.updatedAt,
    finished: 0,
    failed: 0,
    waiting: 0,
    working: 0,
    items: [],
  };
  hub.answer('get', '/agent-morning', nothing);
  const app = await agents.open('/settings');
  fireEvent.press(await screen.findByRole('button', { name: /^Messages/ }));
  fireEvent.press(await screen.findByRole('button', { name: /^While you were away/ }));
  expect(await screen.findByText('Nothing ran by itself')).toBeOnTheScreen();
  expect(app.getPathname()).toBe('/agents/away');
});

test('the owner sets when the morning message comes', async () => {
  await agents.open('/settings/messages');
  const field = 'In the morning, tell me what agents did';
  await screen.findByRole('button', { name: `${field}, 07:30` });
  await chooseInPicker(field, '645');
  await waitFor(() => expect(changes()).toEqual([{ morningAt: '06:45' }]));
  fireEvent.press(await screen.findByRole('button', { name: `${field}, 06:45` }));
  fireEvent.press(await screen.findByRole('button', { name: 'Clear' }));
  await waitFor(() => expect(changes()).toEqual([{ morningAt: '06:45' }, { morningAt: '' }]));
});
