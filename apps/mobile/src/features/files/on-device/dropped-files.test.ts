import { carriesFiles, readDrop } from './dropped-files';

const item = (kind: string, file: File | null, isDirectory = false) => ({
  kind,
  getAsFile: () => file,
  webkitGetAsEntry: () => ({ isDirectory }) as FileSystemEntry,
});
const photo = { name: 'photo.jpg' } as File;

test('only a drag with files is one', () => {
  expect(carriesFiles({ types: ['Files'] })).toBe(true);
  expect(carriesFiles({ types: ['text/plain', 'text/uri-list'] })).toBe(false);
  expect(carriesFiles(null)).toBe(false);
});

test('takes the files, counts the folders and leaves out dragged text', () => {
  const folder = item('file', { name: 'folder' } as File, true);
  expect(readDrop({ items: [item('file', photo), folder, item('string', null)] })).toEqual({
    files: [photo],
    folders: 1,
  });
});
