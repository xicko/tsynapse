import type { Problem, ProblemList } from '@tsynapse/api';
import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { createGate } from '@/testing/gate';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

const hub = installFakeHub();
let list: ProblemList;

const full: Problem = {
  kind: 'disk',
  subject: 'hub',
  title: 'Only 1.2 GB free on the hub',
  detail: 'Its disk has 40 GB.',
  action: 'Delete files in the app.',
  since: '2026-01-02T03:04:05Z',
  urgent: true,
  muted: false,
};
const key: Problem = {
  ...full,
  kind: 'key',
  subject: 'n2',
  deviceId: 'n2',
  title: 'phone: its Tailscale key expires in 9 days',
  urgent: false,
};

beforeEach(() => {
  list = {
    items: [full, key],
    kinds: [
      { kind: 'disk', label: 'The disk of the hub is full', muted: false },
      { kind: 'key', label: 'A Tailscale key expires', muted: false },
    ],
  };
  hub.answer('get', '/problems', () => list);
  hub.answer('patch', '/problem-kinds/{kind}', ({ path, body }) => {
    const kind = path.split('/')[2] ?? '';
    const muted = (body as { muted: boolean }).muted;
    const change = <Item extends { kind: string }>(item: Item) =>
      item.kind === kind ? { ...item, muted } : item;
    list = { items: list.items.map(change), kinds: list.kinds.map(change) };
    return { kind, label: '', muted };
  });
});

afterEach(restoreWindow);

const cards = () => screen.findAllByTestId('problem');

test('the page of the hub says what needs attention and what to do', async () => {
  resizeWindow(1280);
  await openApp(hub, '/hub');
  const [first] = await cards();
  if (!first) throw new Error('no problem is shown');
  expect(within(first).getByText(full.title)).toBeOnTheScreen();
  expect(within(first).getByText(full.action)).toBeOnTheScreen();
  expect(within(first).queryByRole('button', { name: /^Show the device/ })).toBeNull();
  expect(screen.getByRole('button', { name: `Show the device: ${key.title}` })).toBeOnTheScreen();
});

test('what comes after the page is one line below what is being read', async () => {
  const gate = createGate();
  hub.answer('get', '/problems', async () => {
    await gate.pass();
    return list;
  });
  await openApp(hub, '/hub');
  expect(await screen.findByRole('button', { name: /^Address, / })).toBeOnTheScreen();
  await waitFor(() => expect(screen.queryByText('Asking the hub…')).not.toBeOnTheScreen());
  gate.open();
  const line = await screen.findByRole('button', { name: /^Needs attention/ });
  expect(within(line).getByText('Show 2 things')).toBeOnTheScreen();
  expect(screen.queryAllByTestId('problem')).toHaveLength(0);
  const buttons = screen.getAllByRole('button');
  expect(buttons.indexOf(line)).toBeGreaterThan(
    buttons.indexOf(screen.getByRole('button', { name: /^Backups/ })),
  );
  fireEvent.press(line);
  expect(await cards()).toHaveLength(2);
});

test('a muted kind stays in the list and leaves the dot', async () => {
  resizeWindow(1280);
  list = { ...list, items: [full] };
  await openApp(hub, '/hub');
  await cards();
  expect(screen.getByTestId('problem-dot')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: `Mute: ${full.title}` }));
  await waitFor(() => expect(screen.queryByTestId('problem-dot')).not.toBeOnTheScreen());
  await waitFor(() => expect(hub.countOf('patch', '/problem-kinds/disk')).toBe(1));
  expect(await screen.findByText(/no messages about it/)).toBeOnTheScreen();
  expect(
    await screen.findByRole('button', { name: `Tell me again: ${full.title}` }),
  ).toBeOnTheScreen();
});

test('what a person has to check leaves the list after they say so', async () => {
  resizeWindow(1280);
  const restored = {
    ...full,
    kind: 'restored',
    title: 'The hub was restored',
    endsByHand: true,
  };
  list = { ...list, items: [full, restored] };
  hub.answer('put', '/problem-kinds/{kind}/settled', () => {
    list = { ...list, items: [full] };
    return undefined;
  });
  await openApp(hub, '/hub');
  expect(await cards()).toHaveLength(2);
  const [checked, ...others] = screen.getAllByRole('button', { name: /^I have checked this: / });
  if (!checked) throw new Error('nothing can be checked');
  expect(others).toHaveLength(0);
  fireEvent.press(checked);
  await waitFor(() => expect(screen.getAllByTestId('problem')).toHaveLength(1));
  expect(screen.getByText(full.title)).toBeOnTheScreen();
  expect(hub.countOf('put', '/problem-kinds/restored/settled')).toBe(1);
});

test('makes a rule of a problem, for the whole kind', async () => {
  resizeWindow(1280);
  await openApp(hub, '/hub');
  await cards();
  fireEvent.press(screen.getByRole('button', { name: `Make a rule: ${key.title}` }));
  expect(await screen.findByRole('radio', { name: 'There is a problem' })).toBeChecked();
  expect(
    await screen.findByRole('button', { name: 'Which problem, A Tailscale key expires' }),
  ).toBeOnTheScreen();
});

test('on a phone the settings on the bar say why', async () => {
  resizeWindow(390);
  await openApp(hub, '/devices');
  expect(
    await screen.findByRole('button', { name: 'Settings, 2 things need attention' }),
  ).toBeOnTheScreen();
});

test('the settings lead to what needs attention', async () => {
  const app = await openApp(hub, '/settings');
  fireEvent.press(await screen.findByRole('button', { name: 'Hub, 2 things need attention' }));
  await waitFor(() => expect(app.getPathname()).toBe('/hub'));
  expect(await cards()).toHaveLength(2);
});

test('a problem that is over leaves through its event', async () => {
  resizeWindow(1280);
  await openApp(hub, '/hub');
  await cards();
  await hub.connect();
  list = { ...list, items: [] };
  hub.publish({ type: 'problem.updated', data: undefined });
  await waitFor(() => expect(screen.queryByText('Needs attention')).not.toBeOnTheScreen());
  expect(screen.queryByTestId('problem-dot')).toBeNull();
});

test('an older hub has no list and makes no error', async () => {
  resizeWindow(1280);
  hub.fail('get', '/problems', 404);
  await openApp(hub, '/hub');
  await waitFor(() => expect(hub.countOf('get', '/problems')).toBe(1));
  expect(await screen.findByRole('button', { name: /^Address, / })).toBeOnTheScreen();
  expect(screen.queryByText('Needs attention')).toBeNull();
});
