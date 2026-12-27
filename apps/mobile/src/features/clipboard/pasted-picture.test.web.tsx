import { DropAnywhere } from '@/features/files/drop-anywhere/drop-anywhere';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { putPicture } from './put-picture.web';
import { usePastedPicture } from './use-pasted-picture.web';

const mockOpened = jest.fn<undefined, unknown[]>();

jest.mock('@/features/files/open-upload-sheet', () => ({
  openUploadSheet: (...opened: unknown[]) => mockOpened(...opened),
}));
jest.mock('@/features/files/use-recipients', () => ({ useRecipients: () => [] }));
jest.mock('@/features/devices/devices-queries', () => ({ useDevices: () => ({}) }));

const pixels = new Uint8Array([0x89, 0x50, 0x4e, 0x47]);
const fileOf = (type: string) => ({
  name: 'image.png',
  type,
  arrayBuffer: () => Promise.resolve(pixels.buffer),
});
const taken = jest.fn();

function Page({ mayTake = true }: { readonly mayTake?: boolean }) {
  usePastedPicture(taken, mayTake);
  return (
    <>
      <textarea id="field" />
      <DropAnywhere />
    </>
  );
}

async function paste(files: readonly object[], types = ['Files'], on: Element = document.body) {
  const event = new Event('paste', { bubbles: true, cancelable: true });
  Object.assign(event, { clipboardData: { types, files } });
  await doing(() => on.dispatchEvent(event));
}

beforeEach(() => {
  taken.mockClear();
  mockOpened.mockClear();
});

test('a pasted picture is shared and opens no upload, also from the field', async () => {
  const remove = await drawInBrowser(<Page />);
  await paste([fileOf('image/png')]);
  await paste([fileOf('image/jpeg')], ['Files'], document.getElementById('field') ?? undefined);
  expect(taken.mock.calls).toEqual([[pixels], [pixels]]);
  expect(mockOpened).not.toHaveBeenCalled();
  await remove();
});

test('everything else is a file or a text as before', async () => {
  const remove = await drawInBrowser(<Page />);
  await paste([fileOf('application/pdf')]);
  await paste([fileOf('image/png'), fileOf('image/png')]);
  expect(mockOpened).toHaveBeenCalledTimes(2);
  const field = document.getElementById('field') ?? undefined;
  await paste([fileOf('image/png')], ['text/plain', 'Files'], field);
  expect(mockOpened).toHaveBeenCalledTimes(2);
  expect(taken).not.toHaveBeenCalled();
  await remove();
});

test('without the switch a pasted picture is a file', async () => {
  const remove = await drawInBrowser(<Page mayTake={false} />);
  await paste([fileOf('image/png')]);
  expect(taken).not.toHaveBeenCalled();
  expect(mockOpened).toHaveBeenCalledTimes(1);
  await remove();
});

test('the browser hears of the copy at once, before the picture is there', async () => {
  const written: Record<string, Promise<Blob>>[] = [];
  const ClipboardItem = jest.fn((content: Record<string, Promise<Blob>>) => written.push(content));
  Object.assign(globalThis, { ClipboardItem });
  Object.assign(navigator, { clipboard: { write: () => Promise.resolve() } });
  let arrive: (content: ArrayBuffer) => void = () => undefined;
  const copying = putPicture(new Promise((resolve) => (arrive = resolve)), 'image/png');
  expect(written).toHaveLength(1);
  arrive(pixels.buffer);
  await copying;
  const picture = await written[0]?.['image/png'];
  expect(picture?.type).toBe('image/png');
  expect(picture?.size).toBe(pixels.length);
});
