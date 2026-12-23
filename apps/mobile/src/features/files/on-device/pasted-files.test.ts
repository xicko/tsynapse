import { readPaste } from './pasted-files';

const now = new Date(2026, 0, 2, 14, 3, 9);
const file = (name: string, type: string) => ({ name, type }) as File;
const pasted = (files: readonly File[], types: readonly string[] = ['Files']) => ({
  files: files as unknown as FileList,
  types,
});
const names = (...read: Parameters<typeof readPaste>) => readPaste(...read).map(({ name }) => name);

test('a picture without a name gets one that says when it was pasted', () => {
  expect(names(pasted([file('image.png', 'image/png')]), false, now)).toEqual([
    'Screenshot 2026-01-02 14.03.09.png',
  ]);
  expect(names(pasted([file('', 'image/jpeg')]), false, now)).toEqual([
    'Screenshot 2026-01-02 14.03.09.jpg',
  ]);
  expect(names(pasted([file('report.pdf', 'application/pdf')]), false, now)).toEqual([
    'report.pdf',
  ]);
});

test('a text stays a text in a field', () => {
  const cells = pasted([file('image.png', 'image/png')], ['text/plain', 'Files']);
  expect(names(cells, true, now)).toEqual([]);
  expect(names(cells, false, now)).toHaveLength(1);
  expect(names(pasted([file('image.png', 'image/png')]), true, now)).toHaveLength(1);
  expect(names(null, false, now)).toEqual([]);
});
