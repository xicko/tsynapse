import type * as Speak from '@/language/speak';

import type { ChooseFolder } from './types';

const path = 'webkitRelativePath';

function loadChooser(): ChooseFolder | undefined {
  let chooser: ChooseFolder | undefined;
  jest.isolateModules(() => {
    jest.requireActual<typeof Speak>('@/language/speak').speak('en');
    chooser = jest.requireActual<{ readonly chooseFolder?: ChooseFolder }>(
      './sources.web.ts',
    ).chooseFolder;
  });
  return chooser;
}

function inFolder(place: string): File {
  const file = new File(['content'], place.split('/').at(-1) ?? place);
  Object.defineProperty(file, path, { value: place });
  return file;
}

const input = () => document.querySelector<HTMLInputElement>('input[type=file]');

function answer(event: 'change' | 'cancel', files: readonly File[] = []) {
  const opened = input();
  if (!opened) throw new Error('No picker is open.');
  Object.defineProperty(opened, 'files', { value: files });
  opened.dispatchEvent(new Event(event));
}

afterEach(() => {
  Reflect.deleteProperty(HTMLInputElement.prototype, 'webkitdirectory');
});

function browserOpensFolders() {
  Object.defineProperty(HTMLInputElement.prototype, 'webkitdirectory', {
    value: false,
    writable: true,
    configurable: true,
  });
}

test('a browser that opens no folders does not offer it', () => {
  expect(loadChooser()).toBeUndefined();
});

test('takes every file with the folder it lies in', async () => {
  browserOpensFolders();
  const chosen = loadChooser()?.();
  expect(input()?.webkitdirectory).toBe(true);
  answer('change', ['Trip/a.jpg', 'Trip/sea/b.jpg', 'Trip/.DS_Store'].map(inFolder));
  const folder = await chosen;
  expect(folder?.files.map((file) => [file.folder, file.name])).toEqual([
    ['Trip', 'a.jpg'],
    ['Trip/sea', 'b.jpg'],
  ]);
  expect(folder?.problem).toBeUndefined();
  expect(input()).toBeNull();
});

test('nothing happens when the picker is closed, and an empty folder says so', async () => {
  browserOpensFolders();
  const chooser = loadChooser();
  const closed = chooser?.();
  answer('cancel');
  expect(await closed).toEqual({ files: [] });
  const empty = chooser?.();
  answer('change', [inFolder('Trip/.DS_Store')]);
  expect((await empty)?.problem).toBe('There is no file in this folder.');
});
