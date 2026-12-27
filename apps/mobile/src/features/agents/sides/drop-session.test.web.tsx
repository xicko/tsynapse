import { doing, drawInBrowser } from '@/testing/draw-in-browser';
import { until } from '@/testing/turns';

import { DragSession } from './drag-session';
import { DropSession, type DropZone } from './drop-session';

const mockOpenAt = jest.fn();
const mockOpen = jest.fn();
let mockTouch = false;

jest.mock('./shown-sides', () => ({
  openAt: (sessionId: string, place: string) => void mockOpenAt(sessionId, place),
}));
jest.mock('../open-agent', () => ({
  openSession: (sessionId: string) => void mockOpen(sessionId),
}));
jest.mock('@/navigation/layout-store', () => ({ useHasDetails: () => true }));
jest.mock('@/features/terminals/uses-touch', () => ({ usesTouch: () => mockTouch }));

const session = '01940000-0000-7000-8000-000000000001';
const halves: readonly DropZone[] = [
  { place: 'left', left: 0, width: 50 },
  { place: 'right', left: 50, width: 50 },
];
const whole: readonly DropZone[] = [{ place: undefined, left: 0, width: 100 }];

const byId = (id: string) => document.getElementById(id) ?? document.body;
const said = () => document.querySelector('[role=status]')?.textContent;

type Carried = { readonly types: readonly string[]; readonly getData: (type: string) => string };
type Place = { readonly clientX?: number; readonly dataTransfer: Carried };

async function send(kind: string, on: Element, place: Place) {
  const event = new Event(kind, { bubbles: true, cancelable: true });
  Object.assign(event, place);
  await doing(() => on.dispatchEvent(event));
  return event;
}

async function lift(): Promise<Carried> {
  const carried = new Map<string, string>();
  const setData = (type: string, value: string) => void carried.set(type, value);
  await send('dragstart', byId('card'), {
    dataTransfer: Object.assign({ setData }, { types: [], getData: () => '' }),
  });
  return { types: [...carried.keys()], getData: (type) => carried.get(type) ?? '' };
}

const page = (zones: readonly DropZone[]) => (
  <>
    <DragSession sessionId={session}>
      <button id="card" />
    </DragSession>
    <DropSession zones={zones}>
      <div id="chat" />
    </DropSession>
  </>
);

let remove: () => Promise<void>;

beforeEach(async () => {
  mockTouch = false;
  mockOpenAt.mockClear();
  mockOpen.mockClear();
  const box = { left: 100, width: 800 };
  jest.spyOn(Element.prototype, 'getBoundingClientRect').mockReturnValue(box as DOMRect);
  remove = await drawInBrowser(page(halves));
});

afterEach(async () => {
  await remove();
  jest.restoreAllMocks();
});

test('a session dropped on a half opens there', async () => {
  const dataTransfer = await lift();
  await send('dragover', byId('chat'), { clientX: 700, dataTransfer });
  expect(said()).toBe('Open here');
  await send('drop', byId('chat'), { clientX: 700, dataTransfer });
  expect(mockOpenAt).toHaveBeenLastCalledWith(session, 'right');
  await send('drop', byId('chat'), { clientX: 300, dataTransfer });
  expect(mockOpenAt).toHaveBeenLastCalledWith(session, 'left');
  expect(said()).toBeUndefined();
});

test('without room for two it opens as with a click', async () => {
  await remove();
  remove = await drawInBrowser(page(whole));
  await send('drop', byId('chat'), { clientX: 700, dataTransfer: await lift() });
  expect(mockOpen).toHaveBeenCalledWith(session);
  expect(mockOpenAt).not.toHaveBeenCalled();
});

test('files and other things are left to others', async () => {
  const dataTransfer = { types: ['Files'], getData: () => '' };
  const over = await send('dragover', byId('chat'), { clientX: 700, dataTransfer });
  expect(over.defaultPrevented).toBe(false);
  expect(said()).toBeUndefined();
});

test('the hint goes when the drag ends without a word', async () => {
  const dataTransfer = await lift();
  await send('dragover', byId('chat'), { clientX: 700, dataTransfer });
  expect(said()).toBe('Open here');
  await until(() => !said(), 'The hint is still there');
  await send('drop', byId('card'), { clientX: 700, dataTransfer });
  expect(mockOpenAt).not.toHaveBeenCalled();
});

test('a finger that holds a card gets the menu and drags nothing', async () => {
  expect(byId('card').closest('[draggable=true]')).not.toBeNull();
  await remove();
  mockTouch = true;
  remove = await drawInBrowser(page(halves));
  expect(byId('card').closest('[draggable=true]')).toBeNull();
});
