import type { Settings } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { useHubStore } from '@/hub/hub-store';
import { storage, storageKeys } from '@/storage/storage';
import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { renderWithHub } from '@/testing/render-with-hub';
import { useThemeStore } from '@/theme/theme-store';

import { SettingsScreen } from './settings-screen';

const hub = installFakeHub();
const settings: Settings = {
  alertsEnabled: true,
  wakeEnabled: true,
  quietWhileInUse: true,
  updatedAt: '2026-01-02T03:04:05Z',
};
let saved = settings;

const alerts = () => screen.getByRole('switch', { name: 'Device alerts' });
const wake = () => screen.getByRole('switch', { name: 'Wake-on-LAN' });

function store({ body }: FakeRequest) {
  saved = { ...saved, ...(body as object) };
  return saved;
}

afterEach(() => jest.useRealTimers());

beforeEach(() => {
  saved = settings;
  hub.answer('get', '/settings', () => saved);
  hub.answer('patch', '/settings', store);
});

async function open() {
  renderWithHub(hub, <SettingsScreen />);
  await waitFor(() => expect(alerts()).toBeChecked());
}

test('switches cannot be used before the settings are known', async () => {
  hub.answer('get', '/settings', () => new Promise<never>(() => undefined));
  renderWithHub(hub, <SettingsScreen />);
  expect(alerts()).toBeDisabled();
  expect(screen.getAllByText('No data')).toHaveLength(3);
  await act(() => Promise.resolve());
});

test('a change shows at once and sends only that field', async () => {
  const saving = createGate();
  hub.answer('patch', '/settings', async (request) => {
    await saving.pass();
    return store(request);
  });
  await open();
  fireEvent.press(alerts());
  await waitFor(() => expect(saving.wasReached()).toBe(true));
  expect(alerts()).not.toBeChecked();
  expect(alerts()).toBeBusy();
  expect(wake()).not.toBeBusy();
  saving.open();
  await waitFor(() => expect(hub.countOf('get', '/settings')).toBe(2));
  expect(alerts()).not.toBeChecked();
  expect(alerts()).not.toBeBusy();
  expect(hub.requests.find(({ method }) => method === 'PATCH')?.body).toEqual({
    alertsEnabled: false,
  });
});

test('a refused change goes back and says why, without undoing the other switch', async () => {
  await open();
  hub.respond('patch', '/settings', ({ body }) => {
    if (typeof body === 'object' && body && 'alertsEnabled' in body) {
      return new Response('{"detail":"alerts are locked"}', {
        status: 409,
        headers: { 'content-type': 'application/problem+json' },
      });
    }
    return Response.json(store({ method: 'PATCH', path: '/settings', query: {}, body }));
  });
  fireEvent.press(alerts());
  fireEvent.press(wake());
  expect(await screen.findByText('alerts are locked')).toBeOnTheScreen();
  await waitFor(() => expect(alerts()).toBeChecked());
  await waitFor(() => expect(saved.wakeEnabled).toBe(false));
  await waitFor(() => expect(wake()).not.toBeChecked());
});

test('a hub that stops answering gets the changes in their order when it is back', async () => {
  jest.useFakeTimers();
  await open();
  const silent = () => new Promise<never>(() => undefined);
  hub.answer('patch', '/settings', silent);
  fireEvent.press(alerts());
  fireEvent.press(wake());
  await act(() => jest.advanceTimersByTimeAsync(19_000));
  expect(alerts()).toBeBusy();
  expect(wake()).toBeBusy();
  expect(hub.countOf('patch', '/settings')).toBe(1);

  hub.answer('patch', '/settings', store);
  await act(() => jest.advanceTimersByTimeAsync(2_000));
  expect(screen.getAllByText('Waits for the hub')).toHaveLength(2);
  expect(screen.queryByText('Not saved')).toBeNull();
  await act(() => jest.advanceTimersByTimeAsync(2_000));
  expect(screen.queryByText('Waits for the hub')).toBeNull();
  expect(alerts()).not.toBeChecked();
  expect(alerts()).not.toBeBusy();
  expect(wake()).not.toBeChecked();
  expect(wake()).not.toBeBusy();
  expect(saved).toMatchObject({ alertsEnabled: false, wakeEnabled: false });
});

test('the time that an agent waits is chosen here, and only when the hub knows it', async () => {
  await open();
  expect(screen.queryByRole('radiogroup', { name: /An agent waits/ })).toBeNull();
  await hub.connect();
  saved = { ...saved, agentAnswerMinutes: 90 };
  hub.publish({ type: 'settings.updated', data: undefined });
  expect(await screen.findByRole('radio', { name: '90 minutes' })).toBeChecked();
  fireEvent.press(screen.getByRole('radio', { name: '24 hours' }));
  await waitFor(() => expect(saved.agentAnswerMinutes).toBe(1_440));
  await waitFor(() =>
    expect(screen.queryByRole('radio', { name: '90 minutes' })).not.toBeOnTheScreen(),
  );
  expect(screen.getByRole('radio', { name: '24 hours' })).toBeChecked();
  expect(hub.requests.filter(({ method }) => method === 'PATCH').map(({ body }) => body)).toEqual([
    { agentAnswerMinutes: 1_440 },
  ]);
});

test('whether agents go on by themselves is chosen here', async () => {
  const goOn = () => screen.queryByRole('switch', { name: 'Agents go on by themselves' });
  saved = { ...saved, agentsGoOn: true };
  await open();
  await waitFor(() => expect(goOn()).toBeChecked());
  fireEvent.press(screen.getByRole('switch', { name: 'Agents go on by themselves' }));
  await waitFor(() => expect(saved.agentsGoOn).toBe(false));
});

test('how long the output of agents is chosen here', async () => {
  saved = { ...saved, agentHistoryDays: 90 };
  await open();
  expect(await screen.findByRole('radio', { name: '90 days' })).toBeChecked();
  fireEvent.press(screen.getByRole('radio', { name: 'For ever' }));
  await waitFor(() => expect(saved.agentHistoryDays).toBe(0));
  expect(screen.getByRole('radio', { name: 'For ever' })).toBeChecked();
  expect(screen.getByText(/Nothing goes by itself/)).toBeOnTheScreen();
});

test('phones ring again at a computer, and an older hub has no such switch', async () => {
  const quiet = () => screen.queryByRole('switch', { name: 'Quiet while a computer is in use' });
  await open();
  await hub.connect();
  expect(quiet()).toBeChecked();
  fireEvent.press(screen.getByRole('switch', { name: 'Quiet while a computer is in use' }));
  await waitFor(() => expect(saved.quietWhileInUse).toBe(false));
  await waitFor(() => expect(quiet()).not.toBeChecked());
  saved = { alertsEnabled: true, wakeEnabled: true, updatedAt: settings.updatedAt };
  hub.publish({ type: 'settings.updated', data: undefined });
  await waitFor(() => expect(quiet()).not.toBeOnTheScreen());
});

test('a change made on another device arrives through its event', async () => {
  await open();
  await hub.connect();
  saved = { ...saved, wakeEnabled: false };
  hub.publish({ type: 'settings.updated', data: undefined });
  await waitFor(() => expect(wake()).not.toBeChecked());
});

test('the rest of the screen works while the hub fails', async () => {
  hub.fail('get', '/settings', 500, { detail: 'the database is away' });
  renderWithHub(hub, <SettingsScreen />);
  expect(await screen.findByText('the database is away')).toBeOnTheScreen();
  expect(screen.getByRole('radio', { name: 'System' })).toBeChecked();
  fireEvent.press(screen.getByRole('radio', { name: 'Light' }));
  expect(screen.getByRole('radio', { name: 'Light' })).toBeChecked();
  expect(useThemeStore.getState().theme).toBe('light');
  expect(storage.getString(storageKeys.theme)).toBe('light');
});

test('the hub address changes only after the new one was checked', async () => {
  act(() => useHubStore.getState().saveHubUrl(hub.url));
  await open();
  fireEvent.press(screen.getByText('Change Hub Address'));
  const field = await screen.findByLabelText('Hub address');

  hub.reachable = false;
  fireEvent.changeText(field, 'other');
  fireEvent.press(screen.getByText('Check and use'));
  expect(await screen.findByText(/did not answer/)).toBeOnTheScreen();
  expect(useHubStore.getState().hubUrl).toBe(hub.url);

  hub.reachable = true;
  fireEvent.press(screen.getByText('Check and use'));
  await waitFor(() => expect(useHubStore.getState().hubUrl).toBe('http://other:7420'));
  expect(storage.getString(storageKeys.hubUrl)).toBe('http://other:7420');
});

test('the owner sets when the morning message comes', async () => {
  saved = { ...settings, morningAt: '07:30', timeZone: 'Asia/Tokyo' };
  await open();
  const changes = () =>
    hub.requests.filter(({ method }) => method === 'PATCH').map(({ body }) => body);
  expect(await screen.findByRole('radio', { name: '07:30' })).toBeChecked();
  fireEvent.press(screen.getByRole('radio', { name: 'Another time' }));
  const field = await screen.findByLabelText('Time in the morning');
  fireEvent.changeText(field, 'later');
  fireEvent(field, 'blur');
  expect(await screen.findByText('Enter a time such as 07:30')).toBeOnTheScreen();
  expect(changes()).toEqual([]);
  fireEvent.changeText(field, '645');
  fireEvent(field, 'blur');
  await waitFor(() => expect(changes()).toEqual([{ morningAt: '06:45' }]));
  fireEvent.press(screen.getByRole('radio', { name: 'Never' }));
  await waitFor(() => expect(changes()).toEqual([{ morningAt: '06:45' }, { morningAt: '' }]));
});
