import type { Bark } from '@tsynapse/api';
import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { IphoneMessages } from '../iphone-messages';

const hub = installFakeHub();
const path = '/devices/{deviceId}/bark';
const testPath = '/devices/{deviceId}/push-tests';
const address = 'https://bark.example.com/abcdefghijkmnpqrstuvwx/';

let bark: Bark;

beforeEach(() => {
  bark = { state: 'off', mirrored: false };
  hub.answer('get', '/me', {
    deviceId: 'n8',
    deviceName: 'phone',
    displayName: 'Someone',
    hubId: '0199a1b2-0000-7000-8000-000000000001',
    login: 'someone@example.com',
  });
  hub.answer('get', path, () => bark);
  hub.answer('put', path, () => {
    bark = { ...bark, state: 'new', server: 'bark.example.com' };
    return bark;
  });
  hub.answer('post', testPath, () => {
    bark = { ...bark, state: 'works' };
    return undefined;
  });
});

const open = () => renderWithHub(hub, <IphoneMessages />);
const field = () => screen.findByLabelText('Address from Bark');

async function paste(text: string) {
  fireEvent.changeText(await field(), text);
  fireEvent.press(screen.getByRole('button', { name: 'Connect and test' }));
}

test('one press connects and sends a test', async () => {
  open();
  await paste(` ${address} `);
  expect(await screen.findByText(/The Bark server took the message/)).toBeOnTheScreen();
  expect(
    await screen.findByText(/bark\.example\.com\. The last message arrived/),
  ).toBeOnTheScreen();
  expect(screen.queryByLabelText('Address from Bark')).toBeNull();
  expect(hub.requests.find(({ method }) => method === 'PUT')).toMatchObject({
    path: '/devices/n8/bark',
    body: { address },
  });
  expect(hub.requests.find(({ method }) => method === 'POST')).toMatchObject({
    path: '/devices/n8/push-tests',
    query: { provider: 'bark' },
  });
});

test('a wrong address is told at the field, and nothing is tested', async () => {
  hub.fail('put', path, 422, { detail: 'Copy the address in Bark once more.' });
  open();
  await paste('https://example.com');
  expect(await screen.findByText('Copy the address in Bark once more.')).toBeOnTheScreen();
  expect(hub.requests.some(({ method }) => method === 'POST')).toBe(false);
});

test('a device that Bark no longer knows gets a new address in the same place', async () => {
  bark = { state: 'forgotten', server: 'bark.example.com', mirrored: true };
  open();
  expect(await screen.findByText(/no longer knows this address/)).toBeOnTheScreen();
  await paste(address);
  expect(await screen.findByText(/The last message arrived/)).toBeOnTheScreen();
  expect(screen.queryByLabelText('Address from Bark')).toBeNull();
});

test('a failed test says why', async () => {
  bark = { state: 'new', server: 'bark.example.com', mirrored: false };
  hub.fail('post', testPath, 409, { detail: 'The Bark server asks for a password.' });
  open();
  fireEvent.press(await screen.findByRole('button', { name: /Send a test/ }));
  expect(await screen.findByText('The Bark server asks for a password.')).toBeOnTheScreen();
});

test('copies are off until the switch says otherwise, and disconnecting asks and starts over', async () => {
  bark = { state: 'works', server: 'bark.example.com', mirrored: false };
  hub.answer('patch', path, ({ body }) => {
    bark = { ...bark, ...(body as object) };
    return bark;
  });
  hub.answer('delete', path, undefined);
  open();
  const copies = await screen.findByRole('switch', { name: 'Copies from others' });
  expect(copies).not.toBeChecked();
  fireEvent.press(copies);
  await waitFor(() => expect(hub.requests.at(-1)).toMatchObject({ body: { mirrored: true } }));
  await waitFor(() => expect(copies).toBeChecked());
  fireEvent.press(screen.getByRole('button', { name: 'Disconnect' }));
  const question = within(await screen.findByTestId('confirm-sheet'));
  fireEvent.press(question.getByRole('button', { name: 'Disconnect' }));
  expect(await field()).toBeOnTheScreen();
});

test('an older hub is named', async () => {
  hub.fail('get', path, 404);
  open();
  expect(await screen.findByText('The hub needs an update')).toBeOnTheScreen();
});
