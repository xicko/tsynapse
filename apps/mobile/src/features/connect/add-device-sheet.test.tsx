import { act, fireEvent, screen } from '@testing-library/react-native';
import { setStringAsync } from 'expo-clipboard';
import { SheetManager, SheetProvider } from 'react-native-actions-sheet';

import { HubSessionProvider } from '@/hub/hub-session';
import { AppSheets } from '@/sheets/app-sheets';
import { installFakeHub } from '@/testing/fake-hub';
import { renderInApp } from '@/testing/render-in-app';
import { renderWithHub } from '@/testing/render-with-hub';

jest.mock('expo-clipboard', () => ({ setStringAsync: jest.fn(() => Promise.resolve(true)) }));

const hub = installFakeHub();
const code = () => screen.queryByLabelText('Code with the address of the hub');
const open = () => act(() => void SheetManager.show('add-device-sheet'));

test('shows a code and the address to copy', async () => {
  renderWithHub(hub, <></>);
  open();
  expect(await screen.findByText('Connect another device')).toBeOnTheScreen();
  expect(code()).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: /^Copy the address/ }));
  expect(await screen.findByText('Address copied')).toBeOnTheScreen();
  expect(setStringAsync).toHaveBeenCalledWith(hub.url);
});

test('an address that only works here gets no code', async () => {
  renderInApp(
    <HubSessionProvider hubUrl="http://localhost:7420">
      <SheetProvider>
        <AppSheets />
      </SheetProvider>
    </HubSessionProvider>,
  );
  open();
  expect(await screen.findByText(/only works on this computer/)).toBeOnTheScreen();
  expect(code()).toBeNull();
});
