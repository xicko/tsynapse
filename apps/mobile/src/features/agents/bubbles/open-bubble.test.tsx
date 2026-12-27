import type { ChangeSessionInputBody } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { confirm, showToast } from '@tsynapse/ui';

import { phone, resetPhone } from '@/testing/fake-phone';

import { installFakeAgents } from '../testing/fake-agents';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));
jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(),
  showToast: jest.fn(),
}));

const agrees = jest.mocked(confirm);
const toast = jest.mocked(showToast);
const agents = installFakeAgents();
const { hub } = agents;
const sessionPath = '/agent-sessions/{sessionId}';
const inPlace = { kept: false, pinned: false, archived: false };

beforeEach(() => {
  jest.clearAllMocks();
  resetPhone();
  phone.hasBubbles = true;
});

async function chooseInMenu(name: string) {
  const card = await screen.findByRole('button', { name: /^Fix/ });
  fireEvent(card, 'accessibilityAction', { nativeEvent: { actionName: name } });
}

async function openDetails(sessionId: string) {
  await agents.open(`/agents/${sessionId}`);
  fireEvent.press(await screen.findByRole('button', { name: /^Show the details/ }));
}

test('a session becomes a bubble only after a press in its menu', async () => {
  const session = agents.session({ title: 'Fix \u202ethe tests', state: 'idle', ...inPlace });
  await agents.open('/agents');
  await screen.findByRole('button', { name: /^Fix/ });
  expect(phone.bubbleCalls).toEqual([]);
  await chooseInMenu('bubble');
  await waitFor(() =>
    expect(phone.bubbleCalls).toEqual([`open ${session.id} Fix \\u{202E}the tests`]),
  );
  expect(agrees).not.toHaveBeenCalled();
  expect(toast).not.toHaveBeenCalled();
});

test('the details of a session offer it too', async () => {
  const session = agents.session({ title: 'Fix it', state: 'working', ...inPlace });
  await openDetails(session.id);
  fireEvent.press(screen.getByRole('button', { name: 'Open as bubble' }));
  await waitFor(() => expect(phone.bubbleCalls).toEqual([`open ${session.id} Fix it`]));
});

test.each([
  ['a phone without bubbles', false, false],
  ['an archived session', true, true],
])('%s offers none', async (_, hasBubbles, archived) => {
  phone.hasBubbles = hasBubbles;
  const session = agents.session({ title: 'Fix it', state: 'idle', ...inPlace, archived });
  await openDetails(session.id);
  expect(screen.getByRole('button', { name: 'Pin' })).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Open as bubble' })).toBeNull();
});

test('says that bubbles are off and opens their settings only after a yes', async () => {
  phone.bubble = 'bubbles-off';
  agents.session({ title: 'Fix it', state: 'idle', ...inPlace });
  await agents.open('/agents');
  agrees.mockResolvedValueOnce(false);
  await chooseInMenu('bubble');
  await waitFor(() => expect(agrees).toHaveBeenCalledTimes(1));
  expect(agrees.mock.calls[0]?.[0]).toMatchObject({ title: 'Bubbles are off for tsynapse' });
  expect(phone.calls).not.toContain('bubble settings');
  agrees.mockResolvedValueOnce(true);
  await chooseInMenu('bubble');
  await waitFor(() => expect(phone.calls).toContain('bubble settings'));
  expect(toast).not.toHaveBeenCalled();
});

test('says where the settings are when Android does not open them', async () => {
  phone.bubble = 'bubbles-off';
  phone.hasSettingsScreens = false;
  agents.session({ title: 'Fix it', state: 'idle', ...inPlace });
  await agents.open('/agents');
  agrees.mockResolvedValueOnce(true);
  await chooseInMenu('bubble');
  await waitFor(() =>
    expect(toast.mock.calls[0]?.[0]).toMatchObject({ title: 'Could not open the settings' }),
  );
});

test('asks for notifications first, because a bubble is one', async () => {
  phone.bubble = 'messages-off';
  phone.state = { ...phone.state, notificationsAllowed: false };
  agents.session({ title: 'Fix it', state: 'idle', ...inPlace });
  await agents.open('/agents');
  agrees.mockResolvedValueOnce(true);
  await chooseInMenu('bubble');
  await waitFor(() => expect(phone.state.notificationsAllowed).toBe(true));
  expect(agrees.mock.calls[0]?.[0]).toMatchObject({ title: 'Notifications are off' });
});

test('says so when Android shows no bubble although it is allowed', async () => {
  phone.bubble = 'not-shown';
  agents.session({ title: 'Fix it', state: 'idle', ...inPlace });
  await agents.open('/agents');
  await chooseInMenu('bubble');
  await waitFor(() => expect(toast).toHaveBeenCalledTimes(1));
  const [request] = toast.mock.calls[0] ?? [];
  expect(request).toMatchObject({ title: 'Android did not show the bubble', tone: 'error' });
  request?.action?.onPress();
  expect(phone.calls).toContain('bubble settings');
});

test('the bubble of a deleted session goes with everything that was typed in it', async () => {
  const session = agents.session({ title: 'Fix it', state: 'idle', ...inPlace });
  hub.answer('delete', sessionPath, () => undefined);
  await agents.open('/agents');
  agrees.mockResolvedValueOnce(true);
  await chooseInMenu('delete');
  await waitFor(() => expect(phone.bubbleCalls).toEqual([`remove ${session.id} with its draft`]));
});

test('the bubble of an archived session goes, and nothing else takes one away', async () => {
  const session = agents.session({ title: 'Fix it', state: 'idle', ...inPlace });
  hub.answer('patch', sessionPath, ({ body }) => {
    const { pinned = false, archived = false } = body as ChangeSessionInputBody;
    return { ...session, pinned, kept: pinned, archived };
  });
  const changes = () => hub.requests.filter(({ method }) => method === 'PATCH');
  await agents.open('/agents');
  await chooseInMenu('pin');
  await waitFor(() => expect(changes()).toHaveLength(1));
  expect(phone.bubbleCalls).toEqual([]);
  await chooseInMenu('archive');
  await waitFor(() => expect(phone.bubbleCalls).toEqual([`remove ${session.id}`]));
});
