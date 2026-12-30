import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { Text } from '@tsynapse/ui';

import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { LoginGate } from './login-gate';

const hub = installFakeHub();
const me = {
  login: 'someone@example.com',
  displayName: 'Someone',
  deviceId: 'phone',
  deviceName: 'phone.example.test',
  hubId: '01940000-0000-7000-8000-000000000001',
  hubAddresses: [],
};
const refused = {
  type: 'urn:tsynapse:login-refused',
  detail: 'This device is logged in to Tailscale as you@example.com.',
};

const open = () =>
  renderWithHub(
    hub,
    <LoginGate>
      <Text>the pages</Text>
    </LoginGate>,
  );

test('a refused login reads why, and gets in once the hub allows it', async () => {
  hub.fail('get', '/me', 403, refused);
  open();
  expect(await screen.findByText('The hub does not let you in')).toBeOnTheScreen();
  expect(
    screen.getByText(/^This device is logged in to Tailscale as you@example\.com\. Switch/),
  ).toBeOnTheScreen();
  expect(screen.queryByText('the pages')).toBeNull();
  hub.answer('get', '/me', me);
  fireEvent.press(screen.getByRole('button', { name: 'Try again' }));
  expect(await screen.findByText('the pages')).toBeOnTheScreen();
});

test('a refused login can go to another hub', async () => {
  hub.fail('get', '/me', 403, refused);
  open();
  fireEvent.press(await screen.findByRole('button', { name: 'Use another hub' }));
  expect(await screen.findByLabelText('Hub address')).toBeOnTheScreen();
});

test.each([
  ['a phone whose access was taken away', 403],
  ['a hub with a problem', 500],
])('%s keeps its pages', async (_, status) => {
  hub.fail('get', '/me', status, { type: 'urn:tsynapse:no-access', detail: 'no' });
  open();
  await waitFor(() => expect(hub.countOf('get', '/me')).toBeGreaterThan(0));
  expect(screen.getByText('the pages')).toBeOnTheScreen();
});
