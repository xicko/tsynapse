import { act } from 'react';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { DropInto } from './drop-into';

const file = { name: 'photo.jpg', size: 3, type: 'image/jpeg' } as File;
const items = [{ kind: 'file', getAsFile: () => file, webkitGetAsEntry: () => null }];

function drag(kind: string) {
  const event = new Event(kind, { bubbles: true, cancelable: true });
  Object.assign(event, { dataTransfer: { types: ['Files'], items } });
  act(() => void document.getElementById('list')?.dispatchEvent(event));
  return event.defaultPrevented;
}

test('a file dropped on a folder goes into it, and only where that is possible', async () => {
  const names: string[] = [];
  const take = (files: readonly { readonly name: string }[] = []) =>
    names.push(...files.map(({ name }) => name));
  const folder = (onFiles: typeof take | undefined) => (
    <DropInto onFiles={onFiles && ((files) => void onFiles(files))}>
      <div id="list" />
    </DropInto>
  );
  const remove = await drawInBrowser(folder(take));
  expect(drag('dragover')).toBe(true);
  expect(document.body.textContent).toContain('Drop to upload');
  expect(drag('drop')).toBe(true);
  await doing(() => undefined);
  expect(names).toEqual(['photo.jpg']);
  expect(document.body.textContent).not.toContain('Drop to upload');
  await remove();

  const removeOther = await drawInBrowser(folder(undefined));
  expect(drag('dragover')).toBe(false);
  expect(drag('drop')).toBe(false);
  await removeOther();
});
