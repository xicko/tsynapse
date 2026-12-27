import type { showToast } from '@tsynapse/ui';

import type { FilesToSend } from '@/desktop/desktop-shell';
import { drawInBrowser } from '@/testing/draw-in-browser';
import { findShell, installFakeShell } from '@/testing/fake-shell';

import { offerFilesToSend } from './offer-files-to-send.web';
import { dropSource, findSource } from './on-device/sources.web';
import { UnreadableFileError, type ChosenFile } from './on-device/types';
import { useOfferedFiles } from './open-upload-sheet';

type Toast = Parameters<typeof showToast>[0];
type Payload = { readonly files: readonly ChosenFile[] };

const mockOpen = jest.fn((_id: string, _payload: Payload) => undefined);
const mockToast = jest.fn((_toast: Toast) => undefined);

jest.mock('@/sheets/open-sheet', () => ({
  openSheet: (id: string, payload: Payload) => mockOpen(id, payload),
}));
jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  showToast: (toast: Toast) => mockToast(toast),
}));

const shell = installFakeShell();
const letters = new TextEncoder().encode('letters');
const notes = { id: 7, name: 'notes.txt', folder: null, mediaType: 'text/plain', sizeBytes: 7 };
const photo = { id: 8, name: 'b.jpg', folder: 'trip', mediaType: 'image/jpeg', sizeBytes: 9 };

async function offer(found: Partial<FilesToSend> | null) {
  const files = found && { files: [], count: found.files?.length ?? 0, unread: null, ...found };
  shell.calls.takeFilesToSend.mockResolvedValue(files);
  const known = findShell();
  if (known) await offerFilesToSend(known);
}

const opened = () => mockOpen.mock.lastCall?.[1].files ?? [];
const said = () => mockToast.mock.lastCall?.[0].message;

beforeEach(() => {
  mockOpen.mockReset();
  mockToast.mockReset();
});

test('the upload opens with the files, and they keep their folder', async () => {
  await offer({ files: [notes, photo] });
  expect(mockOpen).toHaveBeenCalledTimes(1);
  expect(mockOpen.mock.lastCall?.[0]).toBe('upload-sheet');
  expect(opened().map(({ name, folder, sizeBytes }) => [name, folder, sizeBytes])).toEqual([
    ['notes.txt', undefined, 7],
    ['b.jpg', 'trip', 9],
  ]);
  expect(mockToast).not.toHaveBeenCalled();
});

test('a file is read in pieces until it is sent, and then let go', async () => {
  shell.calls.readFileToSend.mockImplementation((_, start, end) =>
    Promise.resolve(letters.slice(start, end).buffer),
  );
  await offer({ files: [notes] });
  await opened()[0]?.keep('upload-1');
  const source = findSource('upload-1');
  expect(await source?.read(0, 3)).toEqual(letters.slice(0, 3));
  const digest = await source?.digest({
    signal: new AbortController().signal,
    onProgress: () => undefined,
  });
  expect(digest).toBe('7ad8dbe5dbed0dcda5e2fa713de5ddb5b6db23d8b7f4fc0ed2650b5b071107c7');
  expect(shell.calls.forgetFilesToSend).not.toHaveBeenCalled();
  dropSource('upload-1');
  expect(shell.calls.forgetFilesToSend.mock.calls).toEqual([[[7]]]);
  expect(findSource('upload-1')).toBeUndefined();
});

test('a file that changed is one that cannot be read any more', async () => {
  shell.calls.readFileToSend.mockRejectedValue(new Error('it changed after it was chosen'));
  await offer({ files: [notes] });
  await opened()[0]?.keep('upload-2');
  await expect(findSource('upload-2')?.read(0, 3)).rejects.toBeInstanceOf(UnreadableFileError);
});

test('a file that is left out is let go', async () => {
  await offer({ files: [notes] });
  opened()[0]?.discard();
  expect(shell.calls.forgetFilesToSend.mock.calls).toEqual([[[7]]]);
});

test('what is missing is said', async () => {
  await offer({ count: 812 });
  expect(said()).toMatch(/^Up to 500 files can be sent together, and these are 812\./);
  await offer({});
  expect(said()).toBe('There is no file in this folder.');
  expect(mockOpen).not.toHaveBeenCalled();
  await offer({ files: [notes], unread: 'locked.txt' });
  expect(said()).toBe('Could not read "locked.txt".');
  expect(opened()).toHaveLength(1);
});

test('nothing happens when another page took them', async () => {
  await offer(null);
  expect(mockOpen).not.toHaveBeenCalled();
  expect(mockToast).not.toHaveBeenCalled();
});

test('an open upload takes more until it is sent', async () => {
  const add = jest.fn();
  function Sheet({ sent }: { readonly sent: boolean }) {
    useOfferedFiles(add, !sent);
    return null;
  }
  const leaveOpen = await drawInBrowser(<Sheet sent={false} />);
  await offer({ files: [notes] });
  expect(add).toHaveBeenCalledTimes(1);
  expect(mockOpen).not.toHaveBeenCalled();
  await leaveOpen();
  const leaveSent = await drawInBrowser(<Sheet sent />);
  await offer({ files: [photo] });
  expect(add).toHaveBeenCalledTimes(1);
  expect(mockOpen).toHaveBeenCalledTimes(1);
  await leaveSent();
});
