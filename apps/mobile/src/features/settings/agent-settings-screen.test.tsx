import type { AgentMorning, Settings } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeAgents } from '@/features/agents/testing/fake-agents';
import { chooseInPicker } from '@/testing/choose-in-picker';

jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(),
}));

const agents = installFakeAgents();
const { hub } = agents;
const settings: Settings = {
  alertsEnabled: true,
  wakeEnabled: true,
  agentAnswerMinutes: 60,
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
  hub.answer('patch', '/settings', ({ body }) => {
    saved = { ...saved, ...(body as object) };
    return saved;
  });
});

const open = () => agents.open('/settings/agents');

test('the settings lead to those for agents, and from there to what ran by itself', async () => {
  saved = { ...settings, morningAt: '07:30', timeZone: 'Asia/Tokyo' };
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
  fireEvent.press(await screen.findByRole('button', { name: 'Agents' }));
  fireEvent.press(await screen.findByRole('button', { name: /^While you were away/ }));
  expect(await screen.findByText('Nothing ran by itself')).toBeOnTheScreen();
  expect(app.getPathname()).toBe('/agents/away');
});

test('an older hub says that it needs an update', async () => {
  const { agentAnswerMinutes: _, ...older } = settings;
  saved = older;
  await open();
  expect(await screen.findByText('The hub needs an update')).toBeOnTheScreen();
  expect(screen.queryByText(/^Without an answer/)).toBeNull();
});

test('settings that cannot be loaded are named', async () => {
  hub.fail('get', '/settings', 500, { detail: 'the database is away' });
  await open();
  expect(await screen.findByText('the database is away')).toBeOnTheScreen();
  expect(screen.queryByText('The hub needs an update')).toBeNull();
});

test('the time that an agent waits is chosen here', async () => {
  saved = { ...saved, agentAnswerMinutes: 90 };
  await open();
  expect(await screen.findByRole('radio', { name: '90 minutes' })).toBeChecked();
  fireEvent.press(screen.getByRole('radio', { name: '24 hours' }));
  await waitFor(() => expect(saved.agentAnswerMinutes).toBe(1_440));
  await waitFor(() =>
    expect(screen.queryByRole('radio', { name: '90 minutes' })).not.toBeOnTheScreen(),
  );
  expect(screen.getByRole('radio', { name: '24 hours' })).toBeChecked();
  expect(changes()).toEqual([{ agentAnswerMinutes: 1_440 }]);
});

test('whether agents go on by themselves is chosen here', async () => {
  const goOn = () => screen.queryByRole('switch', { name: 'Agents go on' });
  saved = { ...saved, agentsGoOn: true };
  await open();
  await waitFor(() => expect(goOn()).toBeChecked());
  fireEvent.press(screen.getByRole('switch', { name: 'Agents go on' }));
  await waitFor(() => expect(saved.agentsGoOn).toBe(false));
});

test('suggestions are off until they are chosen here, and the switch says what they cost', async () => {
  const suggests = () => screen.queryByRole('switch', { name: /^Suggest the next message/ });
  saved = { ...saved, agentsSuggestMessages: false };
  await open();
  await waitFor(() => expect(suggests()).not.toBeChecked());
  expect(screen.getByText('Claude only, counts toward your limits')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('switch', { name: /^Suggest the next message/ }));
  await waitFor(() => expect(changes()).toEqual([{ agentsSuggestMessages: true }]));
});

test('whether finished worktrees go by themselves is chosen here', async () => {
  const goes = () => screen.queryByRole('switch', { name: 'Tidy worktrees' });
  saved = { ...saved, removeDoneWorktrees: true };
  await open();
  await waitFor(() => expect(goes()).toBeChecked());
  fireEvent.press(screen.getByRole('switch', { name: 'Tidy worktrees' }));
  await waitFor(() => expect(changes()).toEqual([{ removeDoneWorktrees: false }]));
});

test('how long the output of agents is chosen here', async () => {
  saved = { ...saved, agentHistoryDays: 90 };
  await open();
  expect(await screen.findByRole('radio', { name: '90 days' })).toBeChecked();
  expect(screen.getByText('The title and the result stay for a year.')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('radio', { name: 'Never' }));
  await waitFor(() => expect(saved.agentHistoryDays).toBe(0));
  expect(screen.getByRole('radio', { name: 'Never' })).toBeChecked();
  expect(screen.queryByText(/stay for a year/)).not.toBeOnTheScreen();
  expect(confirm).not.toHaveBeenCalled();
});

test('a shorter time deletes older output only after a yes', async () => {
  saved = { ...saved, agentHistoryDays: 0 };
  const sure = jest.mocked(confirm).mockResolvedValueOnce(false).mockResolvedValueOnce(true);
  await open();
  fireEvent.press(await screen.findByRole('radio', { name: '30 days' }));
  await waitFor(() =>
    expect(sure).toHaveBeenCalledWith(
      expect.objectContaining({ title: 'Delete output older than 30 days?' }),
    ),
  );
  expect(changes()).toEqual([]);
  fireEvent.press(screen.getByRole('radio', { name: '30 days' }));
  await waitFor(() => expect(changes()).toEqual([{ agentHistoryDays: 30 }]));
});

test('the owner sets when the morning message comes', async () => {
  saved = { ...settings, morningAt: '07:30', timeZone: 'Asia/Tokyo' };
  await open();
  const field = 'In the morning, tell me what agents did';
  await screen.findByRole('button', { name: `${field}, 07:30` });
  await chooseInPicker(field, '645');
  await waitFor(() => expect(changes()).toEqual([{ morningAt: '06:45' }]));
  fireEvent.press(await screen.findByRole('button', { name: `${field}, 06:45` }));
  fireEvent.press(await screen.findByRole('button', { name: 'Clear' }));
  await waitFor(() => expect(changes()).toEqual([{ morningAt: '06:45' }, { morningAt: '' }]));
});
