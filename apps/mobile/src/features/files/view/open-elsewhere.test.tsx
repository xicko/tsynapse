import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { calls } from '../testing/fake-native-transfers';
import { contentOf } from '../testing/content';
import { FakeFiles } from '../testing/fake-files';
import { OpenElsewhere } from './open-elsewhere';

jest.mock('tsynapse-native', () => jest.requireActual<object>('../testing/fake-native-transfers'));
jest.mock('../on-device/native-digest', () => jest.requireActual<object>('../testing/fake-digest'));

const hub = installFakeHub();
const button = () => screen.queryByRole('button', { name: 'Open in another app' });

function show(name: string, viewType?: string) {
  const file = new FakeFiles(hub).store(name, contentOf(10), viewType ? { viewType } : {});
  renderWithHub(hub, <OpenElsewhere place="row" file={file} />);
  return file;
}

test('another app gets the address of the file on the hub, with its type and its name', async () => {
  const { id } = show('film.mkv', 'video/x-matroska');
  fireEvent.press(await screen.findByRole('button', { name: 'Open in another app' }));
  await waitFor(() => expect(button()).toBeEnabled());
  const address = expect.stringMatching(new RegExp(`^http.*/files/${id}/view$`)) as string;
  expect(calls.openAddress).toHaveBeenCalledWith(address, 'video/x-matroska', 'film.mkv');
  expect(screen.queryByRole('alert')).toBeNull();
});

test('says when no app takes the file from the hub', async () => {
  const none = Object.assign(new Error('none'), { code: 'ERR_NO_APP' });
  calls.openAddress.mockRejectedValueOnce(none);
  show('paper.pdf', 'application/pdf');
  fireEvent.press(await screen.findByRole('button', { name: 'Open in another app' }));
  expect(
    await screen.findByText(/^No app on this phone opens this file from the hub/),
  ).toBeTruthy();
});

test('is not offered for a text, or for a file that the hub does not show', () => {
  show('backup.zip');
  show('notes.txt', 'text/plain; charset=utf-8');
  expect(button()).toBeNull();
});
