import { MenuHost } from '@tsynapse/ui';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';
import { storage, storageKeys } from '@/storage/storage';

import { useLayoutStore } from '../layout-store';
import { PaneDivider } from './pane-divider';
import { usePanelWidth } from '../side-panel/use-panel-width';

import { useListWidth } from './use-list-width';

function Divider() {
  return <PaneDivider {...useListWidth()} />;
}

function PanelDivider() {
  const { covers: _, ...divided } = usePanelWidth();
  return <PaneDivider {...divided} />;
}

const divider = () => {
  const found = document.querySelector<HTMLElement>('[role=separator]');
  if (!found) throw new Error('there is no divider');
  return found;
};
const widthNow = () => Number(divider().getAttribute('aria-valuenow'));
const pointer = (type: string, clientX: number, button = 0) =>
  doing(() => divider().dispatchEvent(new MouseEvent(type, { clientX, button, bubbles: true })));
const press = (key: string) =>
  doing(() => divider().dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true })));

beforeEach(() => {
  HTMLElement.prototype.setPointerCapture = () => undefined;
  useLayoutStore.setState({ listWidth: undefined, panelWidth: undefined });
});

test('dragging the divider changes the width and keeps it once it is let go', async () => {
  const remove = await drawInBrowser(<Divider />, 1400);
  expect(widthNow()).toBe(380);
  await pointer('pointermove', 900);
  expect(widthNow()).toBe(380);
  await pointer('pointerdown', 600);
  await pointer('pointermove', 660);
  expect(widthNow()).toBe(440);
  expect(storage.getNumber(storageKeys.listWidth)).toBeUndefined();
  await pointer('pointerup', 660);
  expect(storage.getNumber(storageKeys.listWidth)).toBe(440);
  await pointer('pointermove', 700);
  expect(widthNow()).toBe(440);
  await remove();
});

test('a press on the divider leaves the keyboard where it is', async () => {
  const remove = await drawInBrowser(<Divider />, 1400);
  const event = new MouseEvent('mousedown', { bubbles: true, cancelable: true });
  await doing(() => divider().dispatchEvent(event));
  expect(event.defaultPrevented).toBe(true);
  await remove();
});

test('the list and the details both keep room', async () => {
  const remove = await drawInBrowser(<Divider />, 1080);
  await pointer('pointerdown', 600);
  await pointer('pointermove', 2000);
  expect(widthNow()).toBe(1080 - 232 - 400);
  await pointer('pointermove', 0);
  expect(widthNow()).toBe(300);
  await remove();
});

test('the keys move the divider and a double click puts it back', async () => {
  const remove = await drawInBrowser(<Divider />, 1400);
  await press('ArrowRight');
  expect(widthNow()).toBe(404);
  await press('ArrowLeft');
  await press('ArrowLeft');
  expect(widthNow()).toBe(356);
  await press('End');
  expect(widthNow()).toBe(640);
  await press('Home');
  expect(widthNow()).toBe(300);
  expect(storage.getNumber(storageKeys.listWidth)).toBe(300);
  await pointer('dblclick', 0);
  expect(widthNow()).toBe(380);
  expect(storage.getNumber(storageKeys.listWidth)).toBeUndefined();
  await remove();
});

test('a panel at the right grows to the left and keeps its own width', async () => {
  const remove = await drawInBrowser(<PanelDivider />, 1400);
  const start = widthNow();
  await pointer('pointerdown', 900);
  await pointer('pointermove', 860);
  await pointer('pointerup', 860);
  expect(widthNow()).toBe(start + 40);
  await press('ArrowRight');
  expect(widthNow()).toBe(start + 16);
  expect(storage.getNumber(storageKeys.panelWidth)).toBe(start + 16);
  expect(storage.getNumber(storageKeys.listWidth)).toBeUndefined();
  await remove();
});

test('a menu on the divider changes the width without dragging', async () => {
  const remove = await drawInBrowser(
    <>
      <Divider />
      <MenuHost />
    </>,
    1400,
  );
  const choose = async (name: string) => {
    await pointer('contextmenu', 600, 2);
    const items = [...document.querySelectorAll<HTMLElement>('[role=menuitem]')];
    await doing(() => items.find(({ textContent }) => textContent === name)?.click());
  };
  await choose('Bigger');
  expect(widthNow()).toBe(476);
  expect(storage.getNumber(storageKeys.listWidth)).toBe(476);
  await choose('Smaller');
  await choose('Smaller');
  expect(widthNow()).toBe(300);
  await choose('Normal size');
  expect(widthNow()).toBe(380);
  expect(storage.getNumber(storageKeys.listWidth)).toBeUndefined();
  await remove();
});
