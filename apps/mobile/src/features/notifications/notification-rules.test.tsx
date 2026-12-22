import type { NotificationRule } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { renderWithHub } from '@/testing/render-with-hub';
import { sheetToClose } from '@/testing/sheet-to-close';

import { NotificationsScreen } from './notifications-screen';

const hub = installFakeHub();
let rules: NotificationRule[] = [];

const rule = (id: string, part: Partial<NotificationRule> = {}): NotificationRule => ({
  id,
  kind: 'text',
  pattern: `pattern ${id}`,
  createdAt: '2026-01-02T03:04:05Z',
  ...part,
});
const button = (name: string | RegExp) => screen.getByRole('button', { name });
const pattern = () => screen.getByLabelText('Text to block');
const sent = () => hub.requests.filter(({ method }) => method === 'POST').map(({ body }) => body);

beforeEach(() => {
  jest.useFakeTimers();
  rules = [rule('1'), rule('2', { kind: 'app', pattern: 'com.example.game', deviceId: 'phone' })];
  hub.answer('get', '/devices', {
    items: [createDevice({ id: 'phone', displayName: 'My phone' })],
  });
  hub.answer('get', '/notifications', { items: [] });
  hub.answer('get', '/notification-rules', () => ({ items: rules }));
  hub.answer('post', '/notification-rules', ({ body }: FakeRequest) => {
    const created = rule('3', body as Partial<NotificationRule>);
    rules = [created, ...rules];
    return created;
  });
});

afterEach(() => jest.useRealTimers());

async function openRules() {
  renderWithHub(hub, <NotificationsScreen />);
  fireEvent.press(await screen.findByRole('button', { name: 'Block rules' }));
}

async function openNewRule() {
  await openRules();
  fireEvent.press(await screen.findByRole('button', { name: 'Add a rule' }));
  await screen.findByText('Add a block rule');
}

test('lists what each rule blocks and where', async () => {
  await openRules();
  expect(await screen.findByText('pattern 1')).toBeOnTheScreen();
  expect(screen.getByText('Text · Every device')).toBeOnTheScreen();
  expect(await screen.findByText('App · My phone')).toBeOnTheScreen();
});

test('explains rules when there are none', async () => {
  rules = [];
  await openRules();
  expect(await screen.findByText(/^Nothing is blocked/)).toBeOnTheScreen();
});

test('adds a rule once for the chosen device and lists it', async () => {
  await openNewRule();
  fireEvent.changeText(pattern(), '  limited offer ');
  fireEvent.press(screen.getByRole('radio', { name: 'My phone' }));
  const add = button('Add');
  fireEvent.press(add);
  fireEvent.press(add);
  expect(await screen.findByText('Rule added')).toBeOnTheScreen();
  expect(sent()).toEqual([{ kind: 'text', pattern: 'limited offer', deviceId: 'phone' }]);
  expect(await screen.findByText('limited offer')).toBeOnTheScreen();
  await sheetToClose('Add a block rule');
});

test('asks for a text before it asks the hub', async () => {
  await openNewRule();
  fireEvent.changeText(pattern(), '   ');
  fireEvent.press(button('Add'));
  expect(screen.getByRole('alert')).toHaveTextContent('Enter a text.');
  fireEvent.changeText(pattern(), 'a');
  expect(screen.queryByRole('alert')).toBeNull();
  expect(sent()).toEqual([]);
});

test('shows what the hub refuses at the field it names', async () => {
  hub.fail('post', '/notification-rules', 422, {
    errors: [
      { location: 'body.pattern', message: 'must not be blank' },
      { location: 'body.deviceId', message: 'this device is not on the tailnet' },
    ],
  });
  await openNewRule();
  fireEvent.changeText(pattern(), 'offer');
  fireEvent.press(button('Add'));
  await waitFor(() => expect(screen.getAllByRole('alert')).toHaveLength(2));
  const [atPattern, atDevice] = screen.getAllByRole('alert');
  expect(atPattern).toHaveTextContent('must not be blank');
  expect(atDevice).toHaveTextContent('this device is not on the tailnet');
  fireEvent.press(screen.getByRole('radio', { name: 'My phone' }));
  expect(screen.getByRole('alert')).toHaveTextContent('must not be blank');
  expect(pattern()).toHaveProp('value', 'offer');
});

test('shows a refusal without a field above the buttons and keeps the form', async () => {
  hub.fail('post', '/notification-rules', 409, { detail: 'this rule already exists' });
  await openNewRule();
  fireEvent.changeText(pattern(), 'offer');
  fireEvent.press(button('Add'));
  expect(await screen.findByRole('alert')).toHaveTextContent('this rule already exists');
  expect(pattern()).toHaveProp('value', 'offer');
  expect(button('Add')).toBeEnabled();
});

test('tells about a failure after the form was closed', async () => {
  const saving = createGate();
  hub.respond('post', '/notification-rules', async () => {
    await saving.pass();
    return new Response('{"detail":"the database is away"}', {
      status: 500,
      headers: { 'content-type': 'application/problem+json' },
    });
  });
  await openNewRule();
  fireEvent.changeText(pattern(), 'offer');
  fireEvent.press(button('Add'));
  await waitFor(() => expect(saving.wasReached()).toBe(true));
  expect(button('Adding…')).toBeDisabled();
  fireEvent.press(button('Cancel'));
  await waitFor(() => expect(screen.queryByText('Add a block rule')).toBeNull());
  saving.open();
  expect(await screen.findByText('Rule not added')).toBeOnTheScreen();
  expect(screen.getByText('the database is away')).toBeOnTheScreen();
});

test('deletes a rule only after it was confirmed', async () => {
  hub.respond('delete', '/notification-rules/{ruleId}', () => {
    rules = rules.slice(1);
    return new Response(null, { status: 204 });
  });
  await openRules();
  const remove = await screen.findByRole('button', { name: 'Delete the rule for pattern 1' });
  fireEvent.press(remove);
  fireEvent.press(await screen.findByRole('button', { name: 'Cancel' }));
  await waitFor(() => expect(screen.queryByText('Delete this rule?')).toBeNull());
  expect(hub.countOf('delete', '/notification-rules/{ruleId}')).toBe(0);
  fireEvent.press(remove);
  fireEvent.press(await screen.findByRole('button', { name: 'Delete' }));
  await waitFor(() => expect(screen.queryByText('pattern 1')).toBeNull());
  expect(hub.requests.at(-2)).toMatchObject({ method: 'DELETE', path: '/notification-rules/1' });
  await sheetToClose('Delete this rule?');
});

test('loads the rest of a long list on request', async () => {
  hub.answer('get', '/notification-rules', ({ query }) =>
    query['cursor'] === '1' ? { items: [rule('0')] } : { items: [rule('1')], nextCursor: '1' },
  );
  await openRules();
  fireEvent.press(await screen.findByRole('button', { name: 'Load more' }));
  expect(await screen.findByText('pattern 0')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Load more' })).toBeNull();
});
