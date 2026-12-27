import type { AgentSession } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { confirm } from '@tsynapse/ui';

import { resizeWindow, restoreWindow } from '@/testing/resize-window';

import { installFakeAgents, noChanges } from '../testing/fake-agents';
import { liveSockets } from '../testing/fake-live';

jest.mock('@/navigation/split/can-divide', () => ({ canDivide: true }));
jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(),
}));

const agents = installFakeAgents();
const { hub } = agents;
const wide = 1440;
const roomForOne = 1200;
const narrow = 800;

let one: AgentSession;
let two: AgentSession;

beforeEach(() => {
  resizeWindow(wide);
  one = agents.session({ title: 'Fix the cart', state: 'idle', kept: false });
  two = agents.session({ title: 'Count the shelves', state: 'idle', kept: false });
  hub.answer('get', '/agent-sessions/{sessionId}/changes', noChanges);
});

afterEach(restoreWindow);

const card = (name: RegExp) => screen.findByRole('button', { name });
const choose = async (name: RegExp, actionName: string) =>
  fireEvent(await card(name), 'accessibilityAction', { nativeEvent: { actionName } });
const fields = () => screen.queryAllByLabelText('Message to the agent');
function nth<Item>(items: readonly Item[], at: number): Item {
  const item = items[at];
  if (item === undefined) throw new Error(`There are only ${items.length}`);
  return item;
}
const write = (at: number, text: string) => fireEvent.changeText(nth(fields(), at), text);
const changesButton = () => nth(screen.getAllByRole('button', { name: 'Show what changed' }), 0);
const written = () => fields().map(({ props }) => String(props.value ?? ''));
const shown = () =>
  screen
    .queryAllByRole('heading', { name: /^(Fix the cart|Count the shelves)$/ })
    .map((title) => String(title.props.children));
const both = () => `/agents?show=${two.id}&left=${encodeURIComponent(`show=${one.id}`)}`;

async function openBoth() {
  const app = await agents.open(both());
  await waitFor(() => expect(fields()).toHaveLength(2));
  return app;
}

test('a session opens beside the shown one, and each side keeps what is typed', async () => {
  const app = await agents.open(`/agents?show=${one.id}`);
  await waitFor(() => expect(fields()).toHaveLength(1));
  write(0, 'for the cart');
  await choose(/^Count the shelves/, 'beside');
  await waitFor(() => expect(shown()).toEqual(['Fix the cart', 'Count the shelves']));
  expect(app.getSearchParams()).toEqual({ show: two.id, left: `show=${one.id}` });
  await waitFor(() => expect(fields()).toHaveLength(2));
  write(1, 'for the shelves');
  expect(written()).toEqual(['for the cart', 'for the shelves']);
});

test('the side that is touched gets the keyboard, and its panel opens there', async () => {
  const app = await openBoth();
  fireEvent(changesButton(), 'pointerDown');
  await waitFor(() =>
    expect(app.getSearchParams()).toEqual({ show: one.id, right: `show=${two.id}` }),
  );
  fireEvent.press(changesButton());
  await waitFor(() => expect(app.getSearchParams()).toMatchObject({ changes: one.id }));
  fireEvent.press(await card(/^Count the shelves/));
  await waitFor(() =>
    expect(app.getSearchParams()).toEqual({
      show: two.id,
      left: `show=${one.id}&changes=${one.id}`,
    }),
  );
});

test('a window without room for two shows the one with the keyboard and forgets nothing', async () => {
  const app = await openBoth();
  write(0, 'not lost');
  act(() => resizeWindow(roomForOne));
  expect(shown()).toEqual(['Count the shelves']);
  expect(fields()).toHaveLength(1);
  act(() => resizeWindow(wide));
  expect(written()).toEqual(['not lost', '']);
  act(() => resizeWindow(narrow));
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/${two.id}`));
  act(() => resizeWindow(wide));
  await waitFor(() => expect(app.getPathnameWithParams()).toBe(both()));
  await waitFor(() => expect(written()).toEqual(['not lost', '']));
});

test('each side has its own artifacts, also after the window was narrow', async () => {
  hub.answer('get', '/agent-sessions/{sessionId}/artifacts', () => ({ items: [] }));
  agents.known.sessions = agents.known.sessions.map((session) => ({
    ...session,
    artifacts: { count: 1, toReview: 0 },
  }));
  const app = await openBoth();
  const lists = () =>
    screen
      .getAllByLabelText('This session')
      .map((side) => within(side).getByRole('tab', { name: 'Artifacts' }));
  const chosen = () => lists().map(({ props }) => Boolean(props['aria-selected']));
  await waitFor(() => expect(chosen()).toEqual([false, false]));
  fireEvent.press(nth(lists(), 1));
  await waitFor(() => expect(app.getSearchParams()).toMatchObject({ view: 'artifacts' }));
  expect(chosen()).toEqual([false, true]);
  act(() => resizeWindow(narrow));
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/${two.id}`));
  await waitFor(() => expect(chosen()).toEqual([true]));
  act(() => resizeWindow(wide));
  await waitFor(() => expect(chosen()).toEqual([false, true]));
  fireEvent.press(await card(/^Fix the cart/));
  await waitFor(() =>
    expect(app.getSearchParams()).toEqual({
      show: one.id,
      right: `show=${two.id}&view=artifacts`,
    }),
  );
  expect(chosen()).toEqual([false, true]);
});

test('a side listens while it is seen, and rests while it is hidden', async () => {
  agents.known.sessions = agents.known.sessions.map((session) => ({
    ...session,
    state: 'working',
  }));
  const listening = () =>
    [one, two].map((session) => liveSockets(session).filter(({ closed }) => !closed).length);
  await openBoth();
  await waitFor(() => expect(listening()).toEqual([1, 1]));
  act(() => resizeWindow(roomForOne));
  await waitFor(() => expect(listening()).toEqual([0, 1]));
  act(() => resizeWindow(wide));
  await waitFor(() => expect(listening()).toEqual([1, 1]));
});

test('without room for two the menu does not open another one', async () => {
  const offers = async () =>
    JSON.stringify((await card(/^Count the shelves/)).props['accessibilityActions']);
  await agents.open(`/agents?show=${one.id}`);
  expect(await offers()).toContain('Open beside');
  act(() => resizeWindow(roomForOne));
  expect(await offers()).not.toContain('Open beside');
});

test('a side can be hidden, and a deleted session leaves the other one', async () => {
  const app = await openBoth();
  fireEvent.press(screen.getByRole('button', { name: 'Hide Fix the cart' }));
  await waitFor(() => expect(app.getPathnameWithParams()).toBe(`/agents?show=${two.id}`));
  await choose(/^Fix the cart/, 'beside');
  await waitFor(() => expect(shown()).toEqual(['Count the shelves', 'Fix the cart']));
  hub.answer('delete', '/agent-sessions/{sessionId}', () => undefined);
  jest.mocked(confirm).mockResolvedValueOnce(true);
  await choose(/^Count the shelves/, 'delete');
  await waitFor(() => expect(app.getPathnameWithParams()).toBe(`/agents?show=${one.id}`));
});
