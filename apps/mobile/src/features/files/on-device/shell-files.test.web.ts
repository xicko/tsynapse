import type { DeliveryProgress, FilesToSend } from '@/desktop/desktop-shell';
import { findShell, installFakeShell } from '@/testing/fake-shell';

import { chooseInShell, handOverCopyOf } from './shell-files.web';
import { chooseFiles, chosenFrom } from './sources.web';

jest.mock('@/desktop/shell', () => jest.requireActual<object>('@/testing/fake-shell'));

const shell = installFakeShell();
const notes = { id: 7, name: 'notes.txt', folder: null, mediaType: 'text/plain', sizeBytes: 7 };

function pick(found: Partial<FilesToSend> | null) {
  const files = found && { files: [], count: found.files?.length ?? 0, unread: null, ...found };
  shell.calls.chooseFilesToSend.mockResolvedValue(files);
}

function installed() {
  const known = findShell();
  if (!known) throw new Error('There is no shell.');
  return known;
}

const pickFolder = () => chooseInShell(installed(), 'folder');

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
  await expect(chooseFiles({ multiple: true })).rejects.toThrow('Could not read "locked.txt".');
  expect(shell.calls.forgetFilesToSend.mock.calls).toEqual([[[7]]]);
});

test('a folder that is too large says so', async () => {
  pick({ count: 812 });
  expect((await pickFolder()).problem).toMatch(/^Up to 500 files can be sent together/);
});

describe('a file of which the page has only the bytes', () => {
  const wish = { id: 'try-1', request: 'upload-1', name: 'film.mp4', recipientId: 'phone' };
  const piece = 4 * 1024 ** 2;
  let onProgress: jest.MockedFunction<(progress: DeliveryProgress) => void>;
  let stopped: AbortController;

  beforeEach(() => {
    onProgress = jest.fn();
    stopped = new AbortController();
  });

  async function handOver(sizeBytes: number) {
    const read = (start: number, end: number) => Promise.resolve(new ArrayBuffer(end - start));
    const { signal } = stopped;
    return handOverCopyOf(installed(), { size: sizeBytes, read })(wish, { signal, onProgress });
  }

  const copied = () =>
    shell.calls.addToCopy.mock.calls.map(([id, { byteLength }]) => [id, byteLength]);

  test('is offered to a phone that fetches straight', () => {
    expect(chosenFrom(new File(['film'], 'film.mp4')).canBeFetched).toBe(true);
  });

  test('goes there from a copy, which is deleted afterwards', async () => {
    shell.calls.beginCopy.mockResolvedValue(4);
    shell.calls.deliverFile.mockImplementation((_copy, _wish, tell) => {
      expect(shell.calls.forgetFilesToSend).not.toHaveBeenCalled();
      tell({ step: 'reading', doneBytes: 1, uploadId: null });
      tell({ step: 'direct', doneBytes: 2, uploadId: null });
      return Promise.resolve('direct');
    });
    expect(await handOver(piece + 3)).toBe('direct');
    expect(shell.calls.beginCopy.mock.calls).toEqual([[piece + 3]]);
    expect(copied()).toEqual([
      [4, piece],
      [4, 3],
    ]);
    expect(shell.calls.deliverFile).toHaveBeenCalledWith(4, wish, expect.anything());
    const steps = onProgress.mock.calls.map(([{ step, doneBytes }]) => [step, doneBytes]);
    expect(steps).toEqual([
      ['reading', piece],
      ['reading', piece + 3],
      ['direct', 2],
    ]);
    expect(shell.calls.forgetFilesToSend.mock.calls).toEqual([[[4]]]);
  });

  test('has a copy too when it is empty', async () => {
    await handOver(0);
    expect(copied()).toEqual([[1, 0]]);
  });

  test('is not copied when the disk has too little room', async () => {
    shell.calls.beginCopy.mockResolvedValue(null);
    await expect(handOver(3)).rejects.toThrow('too little room');
    expect(shell.calls.addToCopy).not.toHaveBeenCalled();
    expect(shell.calls.deliverFile).not.toHaveBeenCalled();
  });

  test('leaves no copy when it is stopped in the middle', async () => {
    shell.calls.addToCopy.mockImplementation(() => {
      stopped.abort();
      return Promise.resolve();
    });
    await expect(handOver(2 * piece)).rejects.toThrow('stopped');
    expect(copied()).toEqual([[1, piece]]);
    expect(shell.calls.deliverFile).not.toHaveBeenCalled();
    expect(shell.calls.forgetFilesToSend.mock.calls).toEqual([[[1]]]);
  });
});
