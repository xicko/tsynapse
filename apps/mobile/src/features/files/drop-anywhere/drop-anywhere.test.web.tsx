import { act } from 'react';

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
  offerFiles: (files: Opened[0], _problem?: string, targetId?: string) =>
    mockOpened.push([files, targetId]),
}));
jest.mock('../use-recipients', () => ({ useRecipients: () => mockTargets }));
jest.mock('@/features/devices/devices-queries', () => ({
  useDevices: () => ({ data: mockDevices }),
}));

const file = { name: 'photo.jpg', size: 3, type: 'image/jpeg' } as File;
const items = [{ kind: 'file', getAsFile: () => file, webkitGetAsEntry: () => null }];

function send(kind: string, on: Element, transfer: object) {
  const event = new Event(kind, { bubbles: true, cancelable: true });
  Object.assign(event, transfer);
  act(() => void on.dispatchEvent(event));
  return event;
}
const drag = (kind: string, on: Element, types = ['Files']) =>
  send(kind, on, { dataTransfer: { types, items } });
const paste = (on: Element, types = ['Files']) =>
  send('paste', on, { clipboardData: { types, files: [file] } });

const byId = (id: string) => document.getElementById(id) ?? document.body;
const said = () => document.querySelector('[role=status]')?.textContent;

async function sent() {
  await doing(() => undefined);
  return mockOpened.map(([files, targetId]) => [files.map(({ name }) => name), targetId]);
}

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
  const over = drag('dragover', byId('page'));
  expect(over.defaultPrevented).toBe(true);
  expect(said()).toBe('Drop to upload');
  const drop = drag('drop', byId('page'));
  expect(drop.defaultPrevented).toBe(true);
  expect(said()).toBeUndefined();
  expect(await sent()).toEqual([[['photo.jpg'], undefined]]);
  await remove();
});

test('a file dropped on a device goes to it, and the hint says what will happen', async () => {
  const remove = await drawInBrowser(<Page />);
  drag('dragover', byId('desk'));
  expect(said()).toBe('Send to desk');
  drag('dragover', byId('laptop'));
  expect(said()).toBe('Send to laptop, as soon as it is back');
  drag('dragover', byId('tv'));
  expect(said()).toBe('Drop to upload. Television takes no files itself');
  drag('dragover', byId('me'));
  expect(said()).toBe('Drop to upload');
  drag('drop', byId('desk'));
  expect(await sent()).toEqual([[['photo.jpg'], 'desk']]);
  await remove();
});

test('the hint goes when the files leave the window', async () => {
  const remove = await drawInBrowser(<Page />);
  jest.useFakeTimers();
  drag('dragover', byId('page'));
  act(() => jest.advanceTimersByTime(600));
  expect(said()).toBe('Drop to upload');
  act(() => jest.advanceTimersByTime(200));
  expect(said()).toBeUndefined();
  jest.useRealTimers();
  await remove();
});

test('a dragged text and a page with a dialog are left alone', async () => {
  const remove = await drawInBrowser(<Page covered />);
  expect(drag('drop', byId('page'), ['text/plain']).defaultPrevented).toBe(false);
  expect(drag('dragover', byId('page')).defaultPrevented).toBe(true);
  expect(said()).toBeUndefined();
  drag('drop', byId('page'));
  paste(byId('page'));
  expect(await sent()).toEqual([]);
  await remove();
});

test('a pasted file opens the upload, a text in a field stays a text', async () => {
  const remove = await drawInBrowser(<Page />);
  expect(paste(byId('field'), ['text/plain', 'Files']).defaultPrevented).toBe(false);
  expect(await sent()).toEqual([]);
  expect(paste(byId('page')).defaultPrevented).toBe(true);
  expect(await sent()).toEqual([[['photo.jpg'], undefined]]);
  await remove();
});
