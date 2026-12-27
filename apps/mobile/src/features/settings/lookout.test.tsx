import type { Lookout as Watch } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { Lookout } from './lookout';

const hub = installFakeHub();
const mini = { deviceId: 'mini', name: 'mini' };
const desk = { deviceId: 'desk', name: 'desk' };
const off: Watch = { enabled: false, isWatched: false, computers: [desk, mini] };
let known: Watch;

const control = () => screen.getByRole('switch', { name: /^Tell me when the hub is away/ });
const sent = () => hub.requests.filter(({ method }) => method === 'PUT').map(({ body }) => body);

beforeEach(() => {
  known = off;
  hub.answer('get', '/lookout', () => known);
  hub.answer('put', '/lookout', ({ body }) => {
    const change = body as Pick<Watch, 'enabled' | 'chosenId'>;
    const watcher = change.chosenId === desk.deviceId ? desk : mini;
    known = { ...off, ...change, ...(change.enabled ? { watcher, isWatched: true } : {}) };
    return undefined;
  });
});

async function open() {
  renderWithHub(hub, <Lookout />);
  await waitFor(() => expect(control()).toBeOnTheScreen());
}

test('it is off at first and says what a computer gets', async () => {
  await open();
  expect(control()).not.toBeChecked();
  expect(
    screen.getByText(
      'One computer of yours may send messages to your phones while the hub is away',
    ),
  ).toBeOnTheScreen();
  expect(screen.queryByRole('radio')).toBeNull();
});

test('the hub finds a computer, and another one can be chosen', async () => {
  await open();
  fireEvent.press(control());
  await screen.findByText('mini may send messages to your phones while the hub is away');
  expect(screen.getByRole('radio', { name: 'Found by itself' })).toBeChecked();
  fireEvent.press(screen.getByRole('radio', { name: 'desk' }));
  await screen.findByText('desk may send messages to your phones while the hub is away');
  await waitFor(() => expect(screen.getByRole('radio', { name: 'desk' })).toBeChecked());
  await waitFor(() => expect(control()).not.toBeBusy());
  fireEvent.press(control());
  await waitFor(() => expect(control()).not.toBeChecked());
  expect(sent()).toEqual([
    { enabled: true },
    { enabled: true, chosenId: 'desk' },
    { enabled: false },
  ]);
});

test('it says why nobody watches', async () => {
  known = { ...off, enabled: true, problem: 'No other computer of yours is always on.' };
  await open();
  expect(screen.getByText('No other computer of yours is always on.')).toBeOnTheScreen();
});

test('a device that may not trust computers can only turn it off', async () => {
  known = { ...off, refusal: 'only a phone or tablet can allow this' };
  await open();
  expect(control()).toBeDisabled();
  expect(screen.getByText('Only a phone or tablet can allow this.')).toBeOnTheScreen();
  screen.unmount();
  known = { ...known, enabled: true, watcher: mini, isWatched: true };
  await open();
  expect(control()).toBeEnabled();
  expect(screen.queryByRole('radio')).toBeNull();
});

test('nothing is shown for a hub that does not know it', async () => {
  hub.fail('get', '/lookout', 404);
  renderWithHub(hub, <Lookout />);
  await waitFor(() => expect(hub.countOf('get', '/lookout')).toBe(1));
  expect(screen.queryByRole('switch')).toBeNull();
});
