import type { FilesToSend } from '@/desktop/desktop-shell';
import { findShell, installFakeShell } from '@/testing/fake-shell';

import { chooseInShell } from './shell-files.web';
import { chooseFiles } from './sources.web';

jest.mock('@/desktop/shell', () => jest.requireActual<object>('@/testing/fake-shell'));

const shell = installFakeShell();
const notes = { id: 7, name: 'notes.txt', folder: null, mediaType: 'text/plain', sizeBytes: 7 };

function pick(found: Partial<FilesToSend> | null) {
  const files = found && { files: [], count: found.files?.length ?? 0, unread: null, ...found };
  shell.calls.chooseFilesToSend.mockResolvedValue(files);
}

function pickFolder() {
  const known = findShell();
  return known && chooseInShell(known, 'folder');
}

test('the shell opens the dialog, so that it knows the place of the files', async () => {
  pick({ files: [notes] });
  const [file] = await chooseFiles({ multiple: true });
  expect(file).toMatchObject({ name: 'notes.txt', sizeBytes: 7, canBeFetched: true });
  await chooseFiles({ multiple: false });
  expect(shell.calls.chooseFilesToSend.mock.calls.map(([kind]) => kind)).toEqual(['files', 'file']);
});

test('nothing is chosen when the dialog is closed', async () => {
  pick(null);
  expect(await chooseFiles({ multiple: true })).toEqual([]);
  expect(await pickFolder()).toEqual({ files: [] });
});

test('a file that cannot be read is not left out without a word', async () => {
  pick({ files: [notes], unread: 'locked.txt' });
  await expect(chooseFiles({ multiple: true })).rejects.toThrow('"locked.txt" could not be read.');
  expect(shell.calls.forgetFilesToSend.mock.calls).toEqual([[[7]]]);
});

test('a folder that is too large says so', async () => {
  pick({ count: 812 });
  expect((await pickFolder())?.problem).toMatch(/^Up to 500 files go at once/);
});
