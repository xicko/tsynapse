import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import type { WirelessAdbState } from 'tsynapse-native';

import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone, rooted, rootIs } from '@/testing/fake-phone';
import { renderWithHub } from '@/testing/render-with-hub';

import { ServicesScreen } from '../services-screen';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const theButton = { name: 'Pair a computer' };

beforeEach(() => {
  resetPhone();
  hub.answer('get', '/devices', { items: [] });
});

async function openScreen(rootPort: Partial<WirelessAdbState> | null = null) {
  phone.state = { ...phone.state, root: rootPort ? rootIs('on') : null };
  phone.wirelessAdb = rootPort && { ...rooted, ...rootPort };
  renderWithHub(hub, <ServicesScreen />);
  await screen.findByText('Connection service');
  await act(() => new Promise((done) => setTimeout(done, 50)));
}

test('a press starts the pairing on the phone', async () => {
  await openScreen();
  fireEvent.press(screen.getByRole('button', theButton));
  await waitFor(() => expect(phone.calls).toContain('pair'));
});

test('without notifications there is no place for the code, so it asks for them first', async () => {
  phone.state = { ...phone.state, notificationsAllowed: false };
  await openScreen();
  fireEvent.press(screen.getByRole('button', theButton));
  await waitFor(() => expect(phone.calls).toContain('pair'));
  expect(phone.state.notificationsAllowed).toBe(true);
});

test('says where to go when Android opens no settings', async () => {
  phone.pairingStarts = 'no-settings';
  await openScreen();
  fireEvent.press(screen.getByRole('button', theButton));
  expect(await screen.findByText('The settings could not be opened')).toBeOnTheScreen();
});

test.each<[string, Partial<WirelessAdbState> | null, boolean, boolean]>([
  ['Android 10 has no codes', null, false, false],
  ['a port that root opened needs no code', { access: 'tailnet' }, true, false],
  ['a port that opens again by itself needs none either', { keptOpen: true }, true, false],
  ['with root, but with the port closed, it is a way', { access: 'closed' }, true, true],
])('%s', async (_, rootPort, canPair, isThere) => {
  phone.canPair = canPair;
  await openScreen(rootPort);
  expect(screen.queryAllByRole('button', theButton)).toHaveLength(isThere ? 1 : 0);
});
