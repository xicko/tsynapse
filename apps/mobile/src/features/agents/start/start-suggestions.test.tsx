import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { problem } from '@/testing/fake-hub';

import { installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;

const field = () => screen.getByLabelText('What should it do?');
const option = (name: string) => screen.findByRole('option', { name });
const pick = (name: string | RegExp) => fireEvent.press(screen.getByRole('checkbox', { name }));

function type(text: string, caret = text.length) {
  fireEvent.changeText(field(), text);
  fireEvent(field(), 'selectionChange', {
    nativeEvent: { selection: { start: caret, end: caret } },
  });
}

async function openStart(offers: readonly string[] = ['commands', 'files']) {
  const [desk] = agents.known.providers.items;
  if (desk) agents.known.providers = { items: [{ ...desk, offers }], problems: [] };
  await agents.open('/agents/start');
  fireEvent(await screen.findByLabelText('What should it do?'), 'focus');
  await agents.wait(100);
}

beforeEach(() => {
  hub.answer('get', '/agent-commands', {
    items: [{ name: 'review', about: 'Look at the changes', insert: '/review' }],
  });
  hub.answer('get', '/agent-files', {
    items: [{ path: 'src/checkout.ts', insert: '@src/checkout.ts' }],
    complete: true,
  });
});

test('the first prompt offers the commands and files of the chosen folder', async () => {
  await openStart();
  pick(/^desk/);
  type('/re');
  fireEvent.press(await option('/review, Look at the changes'));
  expect(field().props['value']).toBe('/review ');
  type('/review @che');
  fireEvent.press(await option('checkout.ts, src'));
  expect(field().props['value']).toBe('/review @src/checkout.ts ');
  await waitFor(() => expect(screen.queryByRole('option')).not.toBeOnTheScreen());
  const askedAt = (wanted: string) =>
    hub.requests.filter(({ path }) => path === wanted).map(({ query }) => query);
  const place = { nodeId: 'desk', provider: 'claude', directory: '/home/me/projects' };
  expect(askedAt('/agent-commands')).toEqual([place]);
  expect(askedAt('/agent-files').at(-1)).toEqual({ ...place, query: 'che', limit: '20' });
});

test('without a folder it says what is missing, and an older computer offers nothing', async () => {
  await openStart([]);
  type('/');
  expect(await screen.findByText('Pick a folder below to see its commands.')).toBeOnTheScreen();
  pick(/^desk/);
  await waitFor(() =>
    expect(screen.queryByText('Pick a folder below to see its commands.')).not.toBeOnTheScreen(),
  );
  expect(hub.countOf('get', '/agent-commands')).toBe(0);
});

test('a hub that is older than the app is named', async () => {
  hub.respond('get', '/agent-commands', () => problem(404));
  await openStart();
  pick(/^desk/);
  type('/');
  expect(
    await screen.findByText('Update the hub to see the commands before the start.'),
  ).toBeOnTheScreen();
});
