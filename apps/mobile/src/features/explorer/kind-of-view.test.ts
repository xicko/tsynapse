import { viewKindByName } from './kind-of-view';

test.each([
  ['roses.JPG', 'picture'],
  ['film.mkv', 'video'],
  ['song.flac', 'sound'],
  ['plan.pdf', 'document'],
  ['main.go', 'text'],
  ['.env', 'text'],
  ['Makefile', 'text'],
  ['drawing.svg', 'text'],
  ['scan.tiff', undefined],
  ['backup.tar.gz', undefined],
  ['letter.docx', undefined],
])('%s is shown as %s', (name, kind) => {
  expect(viewKindByName(name)).toBe(kind);
});
