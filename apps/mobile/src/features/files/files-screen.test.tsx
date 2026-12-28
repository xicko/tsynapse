import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub, problem } from '@/testing/fake-hub';
import { changeNetwork } from '@/testing/fake-network';
import { createGate } from '@/testing/gate';
import { renderWithHub } from '@/testing/render-with-hub';

import { FilesScreen } from './files-screen';
import { contentOf } from './testing/content';
import { resetFileSystem } from './testing/engine-harness';
import { FakeFiles } from './testing/fake-files';
import { nextPick } from './testing/fake-picker';
import { openTab } from './testing/open-tab';

jest.mock('expo-document-picker', () => jest.requireActual<object>('./testing/fake-picker'));
jest.mock('./on-device/native-digest', () => jest.requireActual<object>('./testing/fake-digest'));

const hub = installFakeHub();
let files: FakeFiles;

beforeEach(() => {
  jest.useFakeTimers();
  resetFileSystem();
  files = new FakeFiles(hub);
});

afterEach(() => jest.useRealTimers());

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const press = (name: string | RegExp) => fireEvent.press(button(name));

const sheetCloses = () =>
  waitFor(() => expect(screen.queryByRole('button', { name: 'Upload' })).not.toBeOnTheScreen());

async function upload(name: string, content = contentOf(100)) {
  press('Upload files');
  await screen.findByText('Choose files');
  nextPick(name, content);
  press('Choose files');
  await screen.findByText(name);
  press('Upload');
  await sheetCloses();
}

describe('the list', () => {
  test('says it is loading, then shows each file with its size, age and expiry', async () => {
    const day = 24 * 60 * 60 * 1_000;
    files.store('notes.txt', contentOf(2_000), {
      createdAt: new Date(Date.now() - 3 * day).toISOString(),
      expiresAt: new Date(Date.now() + 2.5 * day).toISOString(),
    });
    renderWithHub(hub, <FilesScreen />);
    expect(screen.getByLabelText('Loading files…')).toBeOnTheScreen();
    const summary = 'notes.txt, 2 KB, 3 days ago, Expires in 2 days';
    expect(await screen.findByRole('button', { name: summary })).toBeOnTheScreen();
    expect(screen.getByText('10 GB free of 100 GB')).toBeOnTheScreen();
    expect(
      screen.getByRole('progressbar', { name: 'Used space on the hub' }),
    ).toHaveAccessibilityValue({ min: 0, max: 100, now: 90 });
  });

  test('says how much unfinished uploads hold', async () => {
    files.unfinishedBytes = 3 * 1000 ** 3;
    renderWithHub(hub, <FilesScreen />);
    expect(await screen.findByText('Files: 0 B · Unfinished: 3 GB')).toBeOnTheScreen();
  });

  test('explains an empty hub', async () => {
    renderWithHub(hub, <FilesScreen />);
    expect(await screen.findByText('No files yet')).toBeOnTheScreen();
    expect(screen.queryByLabelText('Search files')).toBeNull();
  });

  test('says what went wrong and tries again', async () => {
    hub.fail('get', '/file-entries', 503, { detail: 'the files directory is not available' });
    hub.fail('get', '/file-space', 503);
    renderWithHub(hub, <FilesScreen />);
    expect(
      await screen.findByText('Could not load files', undefined, { timeout: 15_000 }),
    ).toBeOnTheScreen();
    expect(screen.getByText('the files directory is not available')).toBeOnTheScreen();
    expect(screen.getByText('The free space on the hub is unknown.')).toBeOnTheScreen();
    files = new FakeFiles(hub);
    files.store('back.txt', contentOf(1));
    fireEvent.press(screen.getByText('Retry'));
    expect(await screen.findByText('back.txt')).toBeOnTheScreen();
  });

  test('says that the phone is offline instead of loading for ever', async () => {
    changeNetwork('NONE');
    hub.reachable = false;
    renderWithHub(hub, <FilesScreen />);
    expect(await screen.findByText('You are offline')).toBeOnTheScreen();
    expect(screen.getByText('The free space on the hub is unknown.')).toBeOnTheScreen();
    hub.reachable = true;
    changeNetwork('WIFI');
    expect(await screen.findByText('No files yet')).toBeOnTheScreen();
    expect(await screen.findByText('10 GB free of 100 GB')).toBeOnTheScreen();
  });

  test('searches on the hub once the typing stops', async () => {
    files.store('budget.xlsx', contentOf(1));
    files.store('photo.jpg', contentOf(1));
    renderWithHub(hub, <FilesScreen />);
    await screen.findByText('photo.jpg');
    const field = screen.getByLabelText('Search files');
    for (const typed of ['b', 'bu', 'bud ']) fireEvent.changeText(field, typed);
    await waitFor(() => expect(screen.queryByText('photo.jpg')).not.toBeOnTheScreen());
    expect(await screen.findByText('budget.xlsx')).toBeOnTheScreen();
    const searches = hub.requests.filter(({ path }) => path === '/file-entries');
    expect(searches.map(({ query }) => query.search)).toEqual([undefined, 'bud']);
    fireEvent.changeText(field, 'nothing');
    expect(await screen.findByText('Nothing here has "nothing" in its name.')).toBeOnTheScreen();
    press('Clear the search');
    expect(await screen.findByText('photo.jpg')).toBeOnTheScreen();
  });

  test('the actions of a row delete its file after a question', async () => {
    files.store('old.txt', contentOf(1));
    renderWithHub(hub, <FilesScreen />);
    const old = await screen.findByRole('button', { name: /^old\.txt/ });
    expect(old.props['accessibilityActions']).toEqual([
      { name: 'open', label: 'Details' },
      { name: 'download', label: 'Download' },
      { name: 'copy-name', label: 'Copy name' },
      { name: 'choose', label: 'Select' },
      { name: 'delete', label: 'Delete' },
    ]);
    fireEvent(old, 'accessibilityAction', { nativeEvent: { actionName: 'delete' } });
    fireEvent.press(await screen.findByRole('button', { name: 'Delete' }));
    expect(await screen.findByText('File deleted')).toBeOnTheScreen();
    await waitFor(() => expect(screen.queryByText('old.txt')).not.toBeOnTheScreen());
  });

  test('follows files that come and go on other devices', async () => {
    const first = files.store('first.txt', contentOf(1));
    renderWithHub(hub, <FilesScreen />);
    await screen.findByText('first.txt');
    await hub.connect();
    const second = files.store('second.txt', contentOf(1));
    hub.publish({ type: 'file.created', data: { fileId: second.id } });
    expect(await screen.findByText('second.txt')).toBeOnTheScreen();
    files.files.delete(first.id);
    hub.publish({ type: 'file.deleted', data: { fileId: first.id } });
    await waitFor(() => expect(screen.queryByText('first.txt')).not.toBeOnTheScreen());
  });
});

describe('uploading', () => {
  test('chooses files, sends them and shows them in the list', async () => {
    renderWithHub(hub, <FilesScreen />);
    await screen.findByText('No files yet');
    press('Upload files');
    await screen.findByText('Choose files');
    expect(button('Upload')).toBeDisabled();
    nextPick('one.txt', contentOf(10));
    nextPick('two.txt', contentOf(2_000));
    press('Choose files');
    await screen.findByText('two.txt');
    press('Leave out one.txt');
    expect(screen.queryByText('one.txt')).toBeNull();
    expect(screen.getByRole('radio', { name: '3 days' })).toBeChecked();
    fireEvent.press(screen.getByRole('radio', { name: 'Never' }));
    expect(screen.getByRole('radio', { name: 'Never' })).toBeChecked();
    press('Upload');
    await sheetCloses();
    expect(await screen.findByText('File uploaded')).toBeOnTheScreen();
    expect(files.onlyUpload().wanted).toMatchObject({ name: 'two.txt', sizeBytes: 2_000 });
    expect(files.onlyUpload().wanted.expiresAt).toBeUndefined();
    expect(hub.countOf('get', '/file-entries')).toBeGreaterThan(1);
  });

  test('does not send what the hub has no room for', async () => {
    files.availableBytes = 1_000;
    renderWithHub(hub, <FilesScreen />);
    await screen.findByText('1 KB free of 100 GB');
    press('Upload files');
    await screen.findByText('Choose files');
    nextPick('large.bin', contentOf(2_000));
    press('Choose files');
    expect(
      await screen.findByText('This needs 2 KB, and the hub has 1 KB free.'),
    ).toBeOnTheScreen();
    expect(button('Upload')).toBeDisabled();
    press('Leave out large.bin');
    expect(screen.queryByRole('alert')).toBeNull();
    press('Cancel');
    await sheetCloses();
  });

  test('says how many files are too many, and goes on after one is left out', async () => {
    renderWithHub(hub, <FilesScreen />);
    await screen.findByText('No files yet');
    press('Upload files');
    await screen.findByText('Choose files');
    for (let place = 1; place <= 501; place += 1) nextPick(`${place}.txt`, contentOf(1));
    press('Choose files');
    expect(
      await screen.findByText(
        'Up to 500 files can be sent together, and these are 501. Make an archive of them and send that.',
      ),
    ).toBeOnTheScreen();
    expect(button('Upload')).toBeDisabled();
    press('Leave out 1.txt');
    expect(button('Upload')).toBeEnabled();
    expect(screen.queryByRole('alert')).toBeNull();
  });

  test('shows the progress, pauses, continues and asks before it stops', async () => {
    const gate = createGate();
    files.uploadLimit = 100;
    files.beforeAppend = async ({ headers }) => {
      if (headers.get('upload-offset') === '100') await gate.pass();
      return undefined;
    };
    renderWithHub(hub, <FilesScreen />);
    await screen.findByText('No files yet');
    await upload('film.mp4', contentOf(200));
    expect(await screen.findByText('Sending film.mp4, 50%')).toBeOnTheScreen();
    await openTab('Sent');
    expect(await screen.findByText('Uploading, 100 B of 200 B')).toBeOnTheScreen();
    expect(
      screen.getByRole('progressbar', { name: 'Progress of film.mp4' }),
    ).toHaveAccessibilityValue({ min: 0, max: 100, now: 50 });
    press('Pause film.mp4');
    expect(
      await screen.findByText(/^Paused, 100 B of 200 B\. The hub keeps it for/),
    ).toBeOnTheScreen();
    press('Continue film.mp4');
    expect(await screen.findByText('Uploading, 100 B of 200 B')).toBeOnTheScreen();
    press('Remove film.mp4');
    expect(await screen.findByText('Stop this upload?')).toBeOnTheScreen();
    press('Cancel');
    await waitFor(() => expect(screen.queryByText('Stop this upload?')).not.toBeOnTheScreen());
    expect(files.uploads.size).toBe(1);
    press('Remove film.mp4');
    await screen.findByText('Stop this upload?');
    press('Stop upload');
    await waitFor(() => expect(files.uploads.size).toBe(0));
    expect(screen.queryByText('film.mp4')).toBeNull();
    gate.open();
  });

  test('a failed hash says so and starts again', async () => {
    files.beforeAppend = ({ bytes }) => {
      bytes[0] = (bytes[0] ?? 0) ^ 1;
      files.beforeAppend = () => undefined;
      return undefined;
    };
    renderWithHub(hub, <FilesScreen />);
    await screen.findByText('No files yet');
    await upload('film.mp4');
    press(/^1 file needs your help/);
    expect(await screen.findByText(/is not the same as the file/)).toBeOnTheScreen();
    press('Start film.mp4 again');
    expect(await screen.findByText('File uploaded')).toBeOnTheScreen();
  });

  test('a full hub says so and continues when asked', async () => {
    files.beforeCreate = () => problem(507);
    renderWithHub(hub, <FilesScreen />);
    await screen.findByText('No files yet');
    await upload('film.mp4');
    await openTab('Sent');
    expect(await screen.findByText(/The hub has no space for this file/)).toBeOnTheScreen();
    files.beforeCreate = () => undefined;
    press('Continue film.mp4');
    expect(await screen.findByText('File uploaded')).toBeOnTheScreen();
  });
});
