import { fireEvent, screen } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { IphoneCodes } from './iphone-codes';

const hub = installFakeHub();

test('the steps come with the address that the automation needs', async () => {
  renderWithHub(hub, <IphoneCodes />);
  expect(screen.queryByText(/Shortcut Input/)).toBeNull();
  fireEvent.press(screen.getByRole('button', { name: /Send codes of this iPhone/ }));
  expect(await screen.findByText(/Shortcut Input/)).toBeOnTheScreen();
  expect(screen.getByText(/\/api\/v1\/text-messages$/)).toBeOnTheScreen();
});
