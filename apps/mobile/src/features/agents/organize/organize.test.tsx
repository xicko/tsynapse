import type { AgentSession, ChangeSessionInputBody } from '@tsynapse/api';
import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { showToast } from '@tsynapse/ui';

import { installFakeAgents } from '../testing/fake-agents';
import { openPart } from '../testing/open-part';

jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  showToast: jest.fn(),
}));

const toast = jest.mocked(showToast);
const agents = installFakeAgents();
const { hub } = agents;
const sessionPath = '/agent-sessions/{sessionId}';
const inPlace = { kept: false, pinned: false, archived: false };

const press = (name: string | RegExp) => fireEvent.press(screen.getByRole('button', { name }));

function changes(): readonly unknown[] {
  return hub.requests.filter(({ method }) => method === 'PATCH').map(({ body }) => body);
}

function shownTitles(list: string): readonly string[] {
  return within(screen.getByTestId(list))
    .getAllByText(/^(Pinned|Working now|Earlier|title .*)$/)
    .map(({ props }) => String(props['children']));
}

async function openDetails(session: AgentSession) {
  await agents.open(`/agents/${session.id}`);
  fireEvent.press(await screen.findByRole('button', { name: /^Show the details/ }));
}

beforeEach(() => {
  hub.answer('patch', sessionPath, ({ path, body }) => {
    const session = agents.known.sessions.find(({ id }) => path.endsWith(id));
    if (!session) throw new Error('No such session');
    const { title, pinned, archived } = body as ChangeSessionInputBody;
    agents.change(session, {
      ...(title === undefined ? {} : { title: title || 'claude in shop' }),
      ...(pinned === undefined ? {} : { pinned, kept: pinned }),
      ...(archived === undefined ? {} : { archived }),
    });
    return agents.known.sessions.find(({ id }) => id === session.id) ?? session;
  });
});

test('a pinned session stays above everything that needs no answer', async () => {
  agents.session({ title: 'title old', state: 'idle', ...inPlace, pinned: true });
  agents.session({ title: 'title idle', state: 'idle', ...inPlace });
  agents.session({ title: 'title running', state: 'working', ...inPlace });
  await agents.open('/agents');
  await screen.findByText('title old');
  expect(shownTitles('agents-list')).toEqual([
    'Pinned',
    'title old',
    'Working now',
    'title running',
    'Earlier',
    'title idle',
  ]);
  expect(screen.getByRole('button', { name: /^title old.*pinned$/ })).toBeOnTheScreen();
});

test('a session is pinned and let go from its details', async () => {
  const session = agents.session({ state: 'idle', ...inPlace });
  await openDetails(session);
  press('Pin');
  await waitFor(() => expect(screen.getByRole('button', { name: 'Unpin' })).toBeEnabled());
  expect(screen.getByText(/^Pinned: on top of the list/)).toBeOnTheScreen();
  press('Unpin');
  await waitFor(() => expect(screen.getByRole('button', { name: 'Pin' })).toBeEnabled());
  expect(changes()).toEqual([{ pinned: true }, { pinned: false }]);
});

test('an archived session leaves the list, can be taken back, and is in the archive', async () => {
  const session = agents.session({ title: 'title done', state: 'idle', ...inPlace });
  agents.session({ title: 'title other', state: 'idle', ...inPlace });
  await openDetails(session);
  press('Archive');
  await waitFor(() => expect(toast).toHaveBeenCalledTimes(1));
  expect(toast.mock.calls[0]?.[0]).toMatchObject({ title: 'Archived', message: 'title done' });
  expect(await screen.findByText(/^Archived: not in the list/)).toBeOnTheScreen();

  await agents.open('/agents');
  await screen.findByText('title other');
  expect(shownTitles('agents-list')).toEqual(['Earlier', 'title other']);
  await openPart('Archive');
  await waitFor(() => expect(shownTitles('query-list')).toEqual(['title done']));

  toast.mock.calls[0]?.[0].action?.onPress();
  await waitFor(() => expect(changes()).toEqual([{ archived: true }, { archived: false }]));
});

test('a session that works cannot be archived', async () => {
  const session = agents.session({ state: 'working', ...inPlace });
  await openDetails(session);
  expect(screen.getByRole('button', { name: 'Archive' })).toBeDisabled();
  expect(
    screen.getByText('Stop the agent first to archive or delete the session.'),
  ).toBeOnTheScreen();
});

test('a session in which messages wait stays, and the hub says why', async () => {
  const session = agents.session({ state: 'stopped', ...inPlace });
  hub.fail('patch', sessionPath, 409, {
    detail: 'messages still wait in this session, send or remove them before you archive it',
  });
  await openDetails(session);
  press('Archive');
  await waitFor(() => expect(toast).toHaveBeenCalledTimes(1));
  expect(toast.mock.lastCall?.[0]).toMatchObject({
    message: expect.stringMatching(/^messages still wait/i) as string,
  });
  expect(screen.getByRole('button', { name: 'Archive' })).toBeEnabled();
});

test('a session gets a name, or the first line of its prompt, or its old name', async () => {
  const prompt = 'Fix the checkout test\nIt fails since yesterday';
  const session = agents.session({ title: 'claude in shop', state: 'idle', prompt, ...inPlace });
  await openDetails(session);
  press('Rename');
  const field = await screen.findByLabelText('Name');
  expect(field).toHaveProp('value', '');
  expect(field).toHaveProp('placeholder', 'Fix the checkout test');
  fireEvent.changeText(field, '  The cart ');
  press('Save');
  await waitFor(() => expect(changes()).toEqual([{ title: 'The cart' }]));

  await waitFor(() => expect(screen.queryByLabelText('Name')).not.toBeOnTheScreen());
  press('Rename');
  expect(await screen.findByLabelText('Name')).toHaveProp('value', 'The cart');
  press('Use “Fix the checkout test”');
  await waitFor(() => expect(changes()).toHaveLength(2));
  expect(changes()[1]).toEqual({ title: 'Fix the checkout test' });
});

test('a hub that only keeps sessions pins with its own word and offers no archive', async () => {
  const session = agents.session({ title: 'title kept', state: 'idle', kept: true });
  hub.answer('patch', sessionPath, () => ({ ...session, kept: false }));
  await agents.open('/agents');
  await screen.findByText('title kept');
  expect(shownTitles('agents-list')).toEqual(['Pinned', 'title kept']);
  await openPart('Archive');
  expect(await screen.findByText('The hub needs an update')).toBeOnTheScreen();

  await openDetails(session);
  expect(screen.queryByRole('button', { name: 'Rename' })).toBeNull();
  expect(screen.queryByRole('button', { name: 'Archive' })).toBeNull();
  press('Unpin');
  await waitFor(() => expect(changes()).toEqual([{ kept: false }]));
});
