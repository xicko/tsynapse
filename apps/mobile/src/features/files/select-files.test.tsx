import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub, problem } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { FilesScreen } from './files-screen';
import { contentOf } from './testing/content';
import { resetFileSystem } from './testing/engine-harness';
import { FakeFiles } from './testing/fake-files';

jest.mock('expo-router', () => ({
  ...jest.requireActual<object>('expo-router'),
  useIsFocused: () => true,
}));
jest.mock('./on-device/native-digest', () => jest.requireActual<object>('./testing/fake-digest'));

const hub = installFakeHub();
let files: FakeFiles;

beforeEach(() => {
  jest.useFakeTimers();
  resetFileSystem();
  files = new FakeFiles(hub);
  for (const name of ['one.txt', 'two.txt', 'three.txt']) files.store(name, contentOf(100));
});

afterEach(() => jest.useRealTimers());

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const row = (name: string) => screen.getByRole('checkbox', { name: new RegExp(name) });
const names = () => [...files.files.values()].map(({ name }) => name);

async function selectTwo() {
  renderWithHub(hub, <FilesScreen />);
  await screen.findByText('one.txt');
  fireEvent(button(/^one\.txt/), 'accessibilityAction', { nativeEvent: { actionName: 'choose' } });
  await screen.findByText('1 selected');
  fireEvent.press(row('three.txt'));
  await screen.findByText('2 selected');
}

test('deletes several files after one question', async () => {
  await selectTwo();
  fireEvent.press(button('Delete'));
  expect(await screen.findByText('Delete 2 files?')).toBeOnTheScreen();
  const [, sure] = screen.getAllByRole('button', { name: 'Delete' });
  if (sure) fireEvent.press(sure);
  expect(await screen.findByText('2 files deleted')).toBeOnTheScreen();
  expect(names()).toEqual(['two.txt']);
  await waitFor(() => expect(screen.queryByText('one.txt')).not.toBeOnTheScreen());
  expect(screen.getByLabelText('Search files')).toBeOnTheScreen();
});

test('says which file was not deleted, and why', async () => {
  await selectTwo();
  const [stuck] = [...files.files.values()].filter(({ name }) => name === 'three.txt');
  hub.respond('delete', `/files/${stuck?.id ?? ''}`, () =>
    problem(500, { detail: 'the disk does not answer' }),
  );
  fireEvent.press(button('Delete'));
  await screen.findByText('Delete 2 files?');
  const [, sure] = screen.getAllByRole('button', { name: 'Delete' });
  if (sure) fireEvent.press(sure);
  expect(await screen.findByText('1 of 2 files not deleted')).toBeOnTheScreen();
  expect(screen.getByText('three.txt: the disk does not answer')).toBeOnTheScreen();
  expect(names()).toEqual(['two.txt', 'three.txt']);
});

test('downloads several files', async () => {
  await selectTwo();
  fireEvent.press(button('Download'));
  await waitFor(() => expect(screen.getAllByText(/Downloaded|Saved|Share/).length).toBe(2));
  expect(screen.queryByText('2 selected')).not.toBeOnTheScreen();
});
