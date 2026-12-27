import { BottomSheet, HintHost, MenuHost, Row, showMenu } from '@tsynapse/ui';
import { SheetHost, SheetManager } from '@tsynapse/ui/sheets';

import { sheets } from '@/sheets/app-sheets';
import { closing, doing, drawInBrowser } from '@/testing/draw-in-browser';

const chosen: string[] = [];
const items = ['Play', 'Restart'].map((label) => ({
  name: label,
  label,
  chosen: label === 'Restart',
  run: () => void chosen.push(label),
}));

function NameSheet() {
  return (
    <BottomSheet id="device-name-sheet" title="New command">
      <Row title="Icon" icon="open" onPress={(event) => showMenu('Icon', items, event)} />
    </BottomSheet>
  );
}

const icon = () => document.querySelector<HTMLElement>('button[aria-label="Icon"]');
const entries = () => [...document.querySelectorAll<HTMLElement>('[role=menuitemradio]')];
const comesAfter = (first: Element | null, second: Element | null | undefined) =>
  Boolean(second && first && first.compareDocumentPosition(second) & 4);
const pressEscape = () =>
  closing(() => {
    for (const kind of ['keydown', 'keyup']) {
      document.activeElement?.dispatchEvent(
        new KeyboardEvent(kind, { key: 'Escape', bubbles: true, cancelable: true }),
      );
    }
  });

let remove: () => Promise<void>;

beforeEach(async () => {
  remove = await drawInBrowser(
    <>
      <SheetHost sheets={{ ...sheets, 'device-name-sheet': NameSheet }} />
      <MenuHost />
      <HintHost />
    </>,
  );
  await doing(() => void SheetManager.show('device-name-sheet'));
});

afterEach(() => remove());

test('a menu that a sheet opens is above it, has the focus and closes alone', async () => {
  await doing(() => icon()?.click());
  expect(comesAfter(icon(), entries()[0])).toBe(true);
  expect(document.querySelector('[role=menu]')?.closest('[aria-modal=true]')).not.toBeNull();
  expect(document.activeElement).toBe(entries()[1]);

  await pressEscape();
  expect(entries()).toEqual([]);
  expect(icon()).not.toBeNull();
  expect(document.activeElement).toBe(icon());

  await doing(() => icon()?.click());
  await closing(() => entries()[0]?.click());
  expect(chosen).toEqual(['Play']);
  expect(icon()).not.toBeNull();
});
