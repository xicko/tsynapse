import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import type { FetchEnd } from '@/desktop/desktop-shell';
import { installFakeHub } from '@/testing/fake-hub';
import { installFakeShell } from '@/testing/fake-shell';
import { renderWithHub } from '@/testing/render-with-hub';

import { FileDetails } from './file-details';
import { FilesScreen } from './files-screen';
import { contentOf } from './testing/content';
import { FakeFiles } from './testing/fake-files';
import { openTab } from './testing/open-tab';

jest.mock('@/desktop/shell', () => jest.requireActual<object>('@/testing/fake-shell'));
jest.mock('./on-device/downloads', () => jest.requireActual<object>('./on-device/downloads.web'));

const hub = installFakeHub();
const shell = installFakeShell();

test('the app of a computer downloads a file itself and lists it until it is there', async () => {
  const film = new FakeFiles(hub).store('film.mp4', contentOf(1_000));
  let end: (end: FetchEnd) => void = () => undefined;
  shell.calls.fetchFile.mockImplementation((_, onProgress) => {
    onProgress({ step: 'hub', doneBytes: 400, uploadId: null });
    return new Promise((resolve) => (end = resolve));
  });
  renderWithHub(
    hub,
    <>
      <FilesScreen />
      <FileDetails fileId={film.id} onStarted={jest.fn()} onDelete={() => jest.fn()} />
    </>,
  );
  fireEvent.press(await screen.findByRole('button', { name: 'Download' }));
  expect(await screen.findByRole('button', { name: 'Downloading…' })).toBeDisabled();
  await openTab('Downloads');
  expect(await screen.findByText('Downloading, 400 B of 1 KB')).toBeOnTheScreen();
  end('fetched');
  expect(await screen.findByText('Nothing is being downloaded')).toBeOnTheScreen();
  await waitFor(() => expect(screen.getByRole('button', { name: 'Download' })).toBeEnabled());
});
