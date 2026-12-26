import { focusManager } from '@tanstack/react-query';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import type { WirelessAdbState } from 'tsynapse-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone, rooted, rootIs } from '@/testing/fake-phone';
import { renderWithHub } from '@/testing/render-with-hub';

import { ServicesScreen } from '../services-screen';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const theButton = { name: 'Pair a computer' };
const desk = { nodeId: 'desk', displayName: 'Desk' };
const laptop = { nodeId: 'laptop', displayName: 'Laptop' };

beforeEach(() => {
  resetPhone();
  hub.answer('get', '/devices', { items: [createDevice({ id: 'this-phone', current: true })] });
  hub.answer('get', '/devices/{deviceId}/adb/pair', { items: [desk, laptop] });
});

afterEach(() => act(() => focusManager.setFocused(undefined)));

async function comeBackAndFind(items: (typeof desk)[]) {
  const asked = () => hub.countOf('get', '/devices/{deviceId}/adb/pair');
  const before = asked();
  hub.answer('get', '/devices/{deviceId}/adb/pair', { items });
  act(() => {
    focusManager.setFocused(false);
    focusManager.setFocused(true);
  });
  await waitFor(() => expect(asked()).toBe(before + 1));
  await act(() => new Promise((done) => setTimeout(done, 50)));
}

async function openScreen(rootPort: Partial<WirelessAdbState> | null = null) {
  phone.state = { ...phone.state, root: rootPort ? rootIs('on') : null };
  phone.wirelessAdb = rootPort && { ...rooted, ...rootPort };
  renderWithHub(hub, <ServicesScreen />);
  await screen.findByText('Connection service');
  await act(() => new Promise((done) => setTimeout(done, 50)));
}

test('a press starts the pairing with the computer that is named', async () => {
  await openScreen();
  expect(await screen.findByText(/^Pairs Desk with this phone/)).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('radio', { name: 'Laptop' }));
  expect(screen.getByText(/^Pairs Laptop with this phone/)).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', theButton));
  await waitFor(() => expect(phone.calls).toContain('pair laptop Laptop'));
});

test('the computer that was named stays, also when another one is better meanwhile', async () => {
  await openScreen();
  expect(await screen.findByText(/^Pairs Desk with this phone/)).toBeOnTheScreen();
  await comeBackAndFind([laptop, desk]);
  expect(screen.getByText(/^Pairs Desk with this phone/)).toBeOnTheScreen();
  expect(screen.getByRole('radio', { name: 'Desk' })).toBeChecked();
});

test('a computer that is gone is not replaced without a choice', async () => {
  await openScreen();
  expect(await screen.findByText(/^Pairs Desk with this phone/)).toBeOnTheScreen();
  await comeBackAndFind([laptop]);
  expect(screen.getByText(/^Desk is not connected any more/)).toBeOnTheScreen();
  expect(screen.getByRole('button', theButton)).toBeDisabled();
  fireEvent.press(screen.getByRole('radio', { name: 'Laptop' }));
  expect(screen.getByText(/^Pairs Laptop with this phone/)).toBeOnTheScreen();
  expect(screen.getByRole('button', theButton)).toBeEnabled();
});

test('nothing starts before a computer is named', async () => {
  hub.fail('get', '/devices/{deviceId}/adb/pair', 503, { detail: 'no computer is connected' });
  await openScreen();
  expect(await screen.findByText('No computer is connected.')).toBeOnTheScreen();
  expect(screen.getByRole('button', theButton)).toBeDisabled();
});

test('without notifications there is no place for the code, so it asks for them first', async () => {
  phone.state = { ...phone.state, notificationsAllowed: false };
  await openScreen();
  fireEvent.press(screen.getByRole('button', theButton));
  await waitFor(() => expect(phone.calls).toContain('pair desk Desk'));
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
