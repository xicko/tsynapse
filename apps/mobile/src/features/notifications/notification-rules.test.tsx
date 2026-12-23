import type { NotificationRule } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { tamaguiConfig } from '@tsynapse/ui';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { holdThenFail } from '@/testing/hold-then-fail';
import { paintedText } from '@/testing/painted-text';
import { renderWithHub } from '@/testing/render-with-hub';
import { sheetToClose } from '@/testing/sheet-to-close';
import { useThemeStore } from '@/theme/theme-store';

import { NotificationsScreen } from './notifications-screen';

const hub = installFakeHub();
const away = 'the database is away';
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
const rulesSheet = () => within(screen.getByTestId('notification-rules-sheet'));
const openRulesWindow = () => within(screen.getByTestId('notification-rules-sheet-window'));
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
  await showRules();
}

async function showRules() {
  fireEvent.press(await screen.findByRole('button', { name: 'Filter' }));
  fireEvent.press(await screen.findByRole('button', { name: 'Blocked apps and words' }));
  await sheetToClose('Apply');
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

test('tells about a failure after the form was closed, above the rules', async () => {
  const saving = holdThenFail(hub, 'post', '/notification-rules', away);
  await openNewRule();
  fireEvent.changeText(pattern(), 'offer');
  fireEvent.press(button('Add'));
  await waitFor(() => expect(saving.wasReached()).toBe(true));
  expect(button('Adding…')).toBeDisabled();
  fireEvent.press(button('Cancel'));
  await waitFor(() => expect(screen.queryByText('Add a block rule')).not.toBeOnTheScreen());
  saving.open();
  expect(await openRulesWindow().findByText('Rule not added')).toBeOnTheScreen();
  expect(openRulesWindow().getByText(away)).toBeOnTheScreen();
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
  await waitFor(() => expect(screen.queryByText('Delete this rule?')).not.toBeOnTheScreen());
  expect(hub.countOf('delete', '/notification-rules/{ruleId}')).toBe(0);
  fireEvent.press(remove);
  fireEvent.press(await screen.findByRole('button', { name: 'Delete' }));
  await waitFor(() => expect(screen.queryByText('pattern 1')).not.toBeOnTheScreen());
  expect(hub.requests.at(-2)).toMatchObject({ method: 'DELETE', path: '/notification-rules/1' });
  await sheetToClose('Delete this rule?');
});

async function confirmDelete() {
  fireEvent.press(await screen.findByRole('button', { name: 'Delete the rule for pattern 1' }));
  fireEvent.press(await screen.findByRole('button', { name: 'Delete' }));
  await sheetToClose('Delete this rule?');
}

test('says at the rule why it was not deleted and lets it be tried again', async () => {
  hub.fail('delete', '/notification-rules/{ruleId}', 500, { detail: away });
  await openRules();
  await confirmDelete();
  expect(await rulesSheet().findByRole('alert')).toHaveTextContent(`Not deleted: ${away}`);
  expect(screen.queryAllByRole('alert')).toHaveLength(1);
  expect(rulesSheet().getByText('pattern 1')).toBeOnTheScreen();
  hub.respond('delete', '/notification-rules/{ruleId}', () => {
    rules = rules.slice(1);
    return new Response(null, { status: 204 });
  });
  await confirmDelete();
  await waitFor(() => expect(screen.queryByText('pattern 1')).not.toBeOnTheScreen());
  expect(screen.queryByRole('alert')).toBeNull();
});

test.each(['light', 'dark'] as const)('every rule is readable on the %s theme', async (theme) => {
  act(() => useThemeStore.setState({ theme }));
  hub.fail('delete', '/notification-rules/{ruleId}', 500, { detail: away });
  await openRules();
  await confirmDelete();
  await rulesSheet().findByRole('alert');
  const texts = paintedText(tamaguiConfig.themes[theme].background.val, 'notification-rules-sheet');
  expect(texts.map(({ text }) => text)).toEqual(
    expect.arrayContaining(['pattern 1', 'Text · Every device', `Not deleted: ${away}`]),
  );
  expect(texts.filter(({ contrast }) => contrast < 4.5)).toEqual([]);
});

test('says that a rule was not deleted after the rules were closed', async () => {
  const deleting = holdThenFail(hub, 'delete', '/notification-rules/{ruleId}', away);
  await openRules();
  await confirmDelete();
  await waitFor(() => expect(deleting.wasReached()).toBe(true));
  fireEvent.press(button('Close'));
  await waitFor(() =>
    expect(screen.queryByTestId('notification-rules-sheet')).not.toBeOnTheScreen(),
  );
  deleting.open();
  expect(await screen.findByText('Rule not deleted')).toBeOnTheScreen();
  expect(screen.getByText(away)).toBeOnTheScreen();
});

test('a rule that is being deleted is still busy when the rules are opened again', async () => {
  const deleting = holdThenFail(hub, 'delete', '/notification-rules/{ruleId}', away);
  await openRules();
  await confirmDelete();
  await waitFor(() => expect(deleting.wasReached()).toBe(true));
  fireEvent.press(button('Close'));
  await waitFor(() =>
    expect(screen.queryByTestId('notification-rules-sheet')).not.toBeOnTheScreen(),
  );
  await showRules();
  const remove = await screen.findByRole('button', { name: 'Delete the rule for pattern 1' });
  expect(remove).toBeBusy();
  deleting.open();
  expect(await openRulesWindow().findByText('Rule not deleted')).toBeOnTheScreen();
  await waitFor(() => expect(remove).not.toBeBusy());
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
