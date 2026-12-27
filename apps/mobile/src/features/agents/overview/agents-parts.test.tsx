import type { AgentSearchHit } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { router } from 'expo-router';

import { createGate } from '@/testing/gate';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

import { openAskBox } from '../questions/ask-box-store';
import { installFakeAgents } from '../testing/fake-agents';
import { openPart, partTab } from '../testing/open-part';

const agents = installFakeAgents();
const { hub } = agents;

const lineFor = (text: string) => ({ name: `${text}. Review` });
const one = lineFor('An agent waits for your answer: Bash');
const two = lineFor('2 agents wait for your answer');
const press = async (query: { readonly name: string | RegExp }) =>
  fireEvent.press(await screen.findByRole('button', query));
const isChosen = (name: 'Agents' | 'Archive') =>
  waitFor(() => expect(partTab(name)).toBeSelected());

afterEach(restoreWindow);

test.each(['left', 'load', 'limits', 'archive'])(
  'a new request is told on the tab %s, which does not list it',
  async (tab) => {
    await agents.open(`/agents?tab=${tab}`);
    await agents.wait(1_000);
    await hub.connect();
    agents.announceApproval(agents.approval(agents.session()));
    expect(await screen.findByRole('button', one)).toBeOnTheScreen();
  },
);

test('the tab with the requests tells nothing twice, and what it listed is known', async () => {
  agents.approval(agents.session());
  await agents.open('/agents');
  expect(await screen.findByRole('button', { name: /^Review the request/ })).toBeOnTheScreen();
  await agents.wait(1_000);
  expect(screen.queryByRole('button', one)).not.toBeOnTheScreen();
  await openPart('Load');
  await agents.wait(1_000);
  expect(screen.queryByRole('button', one)).not.toBeOnTheScreen();
});

test('"Ask" leads to its field when the archive was open last', async () => {
  await agents.open('/agents');
  await openPart('Archive');
  await agents.wait(1_000);
  act(openAskBox);
  await isChosen('Agents');
  expect(await screen.findByLabelText('Your question')).toBeOnTheScreen();
});

test('several requests lead to their list when the archive was open last', async () => {
  await agents.open('/agents');
  await openPart('Archive');
  await agents.wait(1_000);
  await hub.connect();
  agents.approval(agents.session());
  agents.announceApproval(agents.approval(agents.session()));
  await press(two);
  await isChosen('Agents');
  expect(await screen.findAllByRole('button', { name: /^Review the request/ })).toHaveLength(2);
});

test('an address from before the tabs opens the archive', async () => {
  const app = await agents.open('/agents?archive=yes');
  await isChosen('Archive');
  await waitFor(() => expect(app.getPathnameWithParams()).toBe('/agents?tab=archive'));
});

test.each(['left', 'load', 'limits'])('the old address of %s leads to its tab', async (part) => {
  const app = await agents.open(`/agents/${part}`);
  await waitFor(() => expect(app.getPathnameWithParams()).toBe(`/agents?tab=${part}`));
});

test('another number of columns shows each card once', async () => {
  resizeWindow(600);
  agents.session({ title: 'title one' });
  agents.session({ title: 'title two' });
  await agents.open('/agents');
  await screen.findByText('title one');
  const drawn = () => screen.getAllByText(/^title/, { includeHiddenElements: true });
  resizeWindow(900);
  expect(drawn()).toHaveLength(2);
  resizeWindow(600);
  expect(drawn()).toHaveLength(2);
});

describe('beside a session', () => {
  beforeEach(() => resizeWindow(1280));

  test('the archive stays, and what waits elsewhere is still told', async () => {
    const archived = agents.session({ title: 'title done', state: 'idle', archived: true });
    agents.approval(agents.session({ archived: false }));
    agents.approval(agents.session({ archived: false }));
    const app = await agents.open('/agents?tab=archive');
    await screen.findByRole('button', two);
    await press({ name: /^title done/ });
    expect(await screen.findByRole('heading', { name: 'title done' })).toBeOnTheScreen();
    await waitFor(() =>
      expect(app.getSearchParams()).toMatchObject({ show: archived.id, tab: 'archive' }),
    );
    await agents.wait(1_000);
    expect(screen.getByRole('button', two)).toBeOnTheScreen();
  });

  test('a request that opens beside the archive is told no longer', async () => {
    agents.approval(agents.session());
    await agents.open('/agents?tab=archive');
    await press(one);
    expect(await screen.findByRole('heading', { name: 'Request' })).toBeOnTheScreen();
    await isChosen('Archive');
    await waitFor(() => expect(screen.queryByRole('button', one)).not.toBeOnTheScreen());
    act(() => router.navigate('/copied'));
    await agents.wait(1_000);
    expect(screen.queryByRole('button', one)).not.toBeOnTheScreen();
  });
});

describe('a search', () => {
  const field = () => screen.getByRole('searchbox', { name: 'Search agents' });
  const typeSearch = (text: string) => fireEvent.changeText(field(), text);

  test('takes the place of the requests, so a new one is told', async () => {
    const session = agents.session({ title: 'title cart' });
    hub.answer('get', '/agent-search', { items: [{ session }] });
    await agents.open('/agents?q=cart');
    await screen.findByText('title cart');
    await hub.connect();
    agents.announceApproval(agents.approval(agents.session()));
    expect(await screen.findByRole('button', one)).toBeOnTheScreen();
    expect(screen.getByText('title cart')).toBeOnTheScreen();
  });

  test('makes room when several requests are opened', async () => {
    hub.answer('get', '/agent-search', { items: [] });
    agents.approval(agents.session());
    agents.approval(agents.session());
    const app = await agents.open('/agents?q=cart');
    await press(two);
    expect(await screen.findAllByRole('button', { name: /^Review the request/ })).toHaveLength(2);
    expect(field()).toHaveDisplayValue('');
    await agents.wait(1_000);
    expect(app.getPathnameWithParams()).toBe('/agents');
    expect(screen.queryByRole('button', two)).not.toBeOnTheScreen();
  });

  test('and a request beside it is told no longer', async () => {
    resizeWindow(1280);
    hub.answer('get', '/agent-search', { items: [] });
    agents.approval(agents.session());
    await agents.open('/agents?q=cart');
    await press(one);
    expect(await screen.findByRole('heading', { name: 'Request' })).toBeOnTheScreen();
    await waitFor(() => expect(screen.queryByRole('button', one)).not.toBeOnTheScreen());
    expect(field()).toHaveDisplayValue('cart');
  });

  test('keeps what was found while its words go on, and never shows it for other words', async () => {
    const session = agents.session({ title: 'title cart' });
    const gate = createGate();
    const items: readonly AgentSearchHit[] = [{ session }];
    hub.answer('get', '/agent-search', async ({ query }) => {
      if (query['search'] !== 'car') await gate.pass();
      return { items };
    });
    await agents.open('/agents?q=car');
    await screen.findByText('title cart');
    typeSearch('cart');
    await agents.wait(1_000);
    expect(screen.getByText('title cart')).toBeOnTheScreen();
    typeSearch('');
    await agents.wait(1_000);
    typeSearch('login');
    await agents.wait(1_000);
    expect(gate.wasReached()).toBe(true);
    expect(screen.queryByText('title cart')).not.toBeOnTheScreen();
    expect(screen.getByLabelText('Searching…')).toBeOnTheScreen();
    act(gate.open);
  });
});
