import type { ChosenFile } from '../on-device/types';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import { DropAnywhere } from './drop-anywhere';
import { takesDropsFor } from './takes-drops';

type Opened = readonly [files: readonly ChosenFile[], targetId: string | undefined];

const mockOpened: Opened[] = [];
const mockTargets = [
  { id: 'desk', name: 'desk', connected: true },
  { id: 'laptop', name: 'laptop', connected: false },
];
const mockDevices = [
  { id: 'tv', displayName: 'Television', current: false },
  { id: 'me', displayName: 'This one', current: true },
];

jest.mock('../open-upload-sheet', () => ({
  openUploadSheet: (...opened: Opened) => mockOpened.push(opened),
}));
jest.mock('../use-recipients', () => ({ useRecipients: () => mockTargets }));
jest.mock('@/features/devices/devices-queries', () => ({
  useDevices: () => ({ data: mockDevices }),
}));

const file = { name: 'photo.jpg', size: 3, type: 'image/jpeg' } as File;
const items = [{ kind: 'file', getAsFile: () => file, webkitGetAsEntry: () => null }];

async function send(kind: string, on: Element, transfer: object) {
  const event = new Event(kind, { bubbles: true, cancelable: true });
  Object.assign(event, transfer);
  await doing(() => on.dispatchEvent(event));
  return event;
}
const drag = (kind: string, on: Element, types = ['Files']) =>
  send(kind, on, { dataTransfer: { types, items } });
const paste = (on: Element, types = ['Files']) =>
  send('paste', on, { clipboardData: { types, files: [file] } });

const byId = (id: string) => document.getElementById(id) ?? document.body;
const said = () => document.querySelector('[role=status]')?.textContent;
const sent = () => mockOpened.map(([files, targetId]) => [files.map(({ name }) => name), targetId]);

function Page({ covered = false }: { readonly covered?: boolean }) {
  return (
    <>
      <div id="page" />
      {['desk', 'laptop', 'tv', 'me'].map((id) => (
        <div key={id} {...takesDropsFor(id)}>
          <span id={id} />
        </div>
      ))}
      <input id="field" />
      {covered ? <div role="dialog" /> : null}
      <DropAnywhere />
    </>
  );
}

beforeEach(() => mockOpened.splice(0));

test('a file dropped anywhere opens the upload, and the page stays', async () => {
  const remove = await drawInBrowser(<Page />);
  const over = await drag('dragover', byId('page'));
  expect(over.defaultPrevented).toBe(true);
  expect(said()).toBe('Drop to upload');
  const drop = await drag('drop', byId('page'));
  expect(drop.defaultPrevented).toBe(true);
  expect(said()).toBeUndefined();
  expect(sent()).toEqual([[['photo.jpg'], undefined]]);
  await remove();
});

test('a file dropped on a device goes to it, and the hint says what will happen', async () => {
  const remove = await drawInBrowser(<Page />);
  await drag('dragover', byId('desk'));
  expect(said()).toBe('Send to desk');
  await drag('dragover', byId('laptop'));
  expect(said()).toBe('Send to laptop, as soon as it is back');
  await drag('dragover', byId('tv'));
  expect(said()).toBe('Drop to upload. Television takes no files itself');
  await drag('dragover', byId('me'));
  expect(said()).toBe('Drop to upload');
  await drag('drop', byId('desk'));
  expect(sent()).toEqual([[['photo.jpg'], 'desk']]);
  await remove();
});

test('the hint goes when the files leave the window', async () => {
  const remove = await drawInBrowser(<Page />);
  await drag('dragover', byId('page'));
  await doing(() => undefined);
  expect(said()).toBe('Drop to upload');
  await new Promise((resolve) => setTimeout(resolve, 800));
  await doing(() => undefined);
  expect(said()).toBeUndefined();
  await remove();
});

test('a dragged text and a page with a dialog are left alone', async () => {
  const remove = await drawInBrowser(<Page covered />);
  expect((await drag('drop', byId('page'), ['text/plain'])).defaultPrevented).toBe(false);
  expect((await drag('dragover', byId('page'))).defaultPrevented).toBe(true);
  expect(said()).toBeUndefined();
  await drag('drop', byId('page'));
  await paste(byId('page'));
  expect(sent()).toEqual([]);
  await remove();
});

test('a pasted file opens the upload, a text in a field stays a text', async () => {
  const remove = await drawInBrowser(<Page />);
  expect((await paste(byId('field'), ['text/plain', 'Files'])).defaultPrevented).toBe(false);
  expect(sent()).toEqual([]);
  expect((await paste(byId('page'))).defaultPrevented).toBe(true);
  expect(sent()).toEqual([[['photo.jpg'], undefined]]);
  await remove();
});
