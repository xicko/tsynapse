import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { File, Paths } from 'expo-file-system';

import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { LicensesScreen } from './licenses-screen';

const hub = installFakeHub();
const line = '-'.repeat(72);
const ownList = new File(Paths.bundle, 'licenses.txt');

const library = (name: string) => screen.getByRole('button', { name });

afterEach(() => {
  if (ownList.exists) ownList.delete();
});

test('shows the libraries of this app, and the text of one after a press', async () => {
  await ownList.write(
    `MIT License\n\n${line}\nreact 19 (MIT) https://react.test\n\nPermission granted\n`,
  );
  renderWithHub(hub, <LicensesScreen />);
  fireEvent.press(await screen.findByRole('button', { name: 'react 19, MIT' }));
  expect(screen.getByText('Permission granted')).toBeOnTheScreen();
  expect(library('Open the page of react 19')).toBeOnTheScreen();
  fireEvent.press(library('react 19, MIT'));
  expect(screen.queryByText('Permission granted')).toBeNull();
  fireEvent.changeText(screen.getByLabelText('Find a library or a license'), 'gpl');
  expect(screen.getByText('No library has this in its name or its license.')).toBeOnTheScreen();
  expect(hub.countOf('get', '/licenses')).toBe(0);
});

test('shows the libraries of the hub and the computers', async () => {
  hub.answer('get', '/licenses', () => ({
    text: `MIT\n\n${line}\npgx 5 https://pgx.test\n\nText\n`,
  }));
  renderWithHub(hub, <LicensesScreen />);
  expect(await screen.findByText('No list in this app')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('radio', { name: 'Hub and computers' }));
  await waitFor(() => expect(library('pgx 5')).toBeOnTheScreen());
});

test('an older hub is asked to be updated', async () => {
  hub.fail('get', '/licenses', 404, { detail: 'there is no such route' });
  renderWithHub(hub, <LicensesScreen />);
  fireEvent.press(await screen.findByRole('radio', { name: 'Hub and computers' }));
  expect(await screen.findByText('The hub needs an update')).toBeOnTheScreen();
});
