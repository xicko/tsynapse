import { MenuHost, Row, showMenu, type MenuItem } from '@tsynapse/ui';

import { doing, drawInBrowser } from '@/testing/draw-in-browser';

const calls: string[] = [];
const item = (name: string, label: string, part: Partial<MenuItem> = {}): MenuItem => ({
  name,
  label,
  run: () => calls.push(name),
  ...part,
});
const actions = [
  item('details', 'Details'),
  item('wake', 'Wake', { blocked: 'It is on' }),
  item('copy', 'Copy IP'),
  item('delete', 'Delete', { danger: true }),
];

const picks = [
  item('one', 'Turn 1', { chosen: false, detail: '3 files' }),
  item('two', 'Turn 2', { chosen: true, detail: '1 file' }),
];

const inParts = [
  item('details', 'Details'),
  item('lock', 'Lock', { part: 'Power' }),
  item('sleep', 'Sleep', { part: 'Power' }),
  item('delete', 'Delete', { danger: true }),
];

let remove: () => Promise<void>;

const menu = () => document.querySelector<HTMLElement>('[role="menu"]');
const entries = () => [...document.querySelectorAll<HTMLElement>('[role^="menuitem"]')];
const row = () => document.querySelector<HTMLElement>('button[aria-label^="laptop"]');
const partOf = (part: Element) => [part.getAttribute('aria-label'), part.textContent];
const focused = () => document.activeElement?.textContent;

async function rightClick(target: Element | null = row(), at = { clientX: 40, clientY: 50 }) {
  const event = new MouseEvent('contextmenu', { ...at, bubbles: true, cancelable: true });
  await doing(() => target?.dispatchEvent(event));
  return event.defaultPrevented;
}

async function press(key: string) {
  for (const kind of ['keydown', 'keyup']) {
    const event = new KeyboardEvent(kind, { key, bubbles: true, cancelable: true });
    await doing(() => document.activeElement?.dispatchEvent(event));
  }
}

beforeEach(async () => {
  calls.length = 0;
  remove = await drawInBrowser(
    <>
      <Row title="laptop" icon="open" actions={actions} onPress={() => calls.push('press')} />
      <Row title="plain" icon="open" onPress={() => undefined} />
      <Row title="opens" icon="open" onPress={(event) => showMenu('opens', actions, event)} />
      <Row title="parts" icon="open" onPress={(event) => showMenu('parts', inParts, event)} />
      <Row title="picks" icon="open" onPress={(event) => showMenu('picks', picks, event)} />
      <input aria-label="field" />
      <MenuHost />
    </>,
  );
});

afterEach(async () => {
  await press('Escape');
  await remove();
});

test('a screen reader hears whose menu it is', async () => {
  await rightClick();
  expect(menu()?.getAttribute('aria-label')).toBe('laptop');
  await press('Escape');
  await doing(() => document.querySelector<HTMLElement>('button[aria-label^="picks"]')?.click());
  expect(menu()?.getAttribute('aria-label')).toBe('picks');
  await press('Escape');
});

test('a click presses the row, and a right click opens its menu', async () => {
  await doing(() => row()?.click());
  expect(calls).toEqual(['press']);
  expect(menu()).toBeNull();

  expect(await rightClick()).toBe(true);
  expect(entries().map(({ textContent }) => textContent)).toEqual([
    'Details',
    'WakeIt is on',
    'Copy IP',
    'Delete',
  ]);
  await doing(() => entries()[2]?.click());
  expect(calls).toEqual(['press', 'copy']);
  expect(menu()).toBeNull();
  expect(document.activeElement).toBe(row());
});

test('what belongs together has a name, and what takes something away stands alone', async () => {
  await doing(() => document.querySelector<HTMLElement>('button[aria-label="parts"]')?.click());
  expect([...(menu()?.children ?? [])].map(partOf)).toEqual([
    [null, 'Details'],
    ['Power', 'LockSleep'],
    [null, 'Delete'],
  ]);
  await press('End');
  await press('ArrowUp');
  expect(focused()).toBe('Sleep');
});

test('what is not possible now says why and does nothing', async () => {
  await rightClick();
  const wake = entries()[1];
  expect(wake?.getAttribute('aria-disabled')).toBe('true');
  await doing(() => wake?.click());
  expect(calls).toEqual([]);
  expect(menu()).not.toBeNull();
});

test('arrows, letters, Home, End and Escape work', async () => {
  await rightClick();
  expect(focused()).toBe('Details');
  await press('ArrowDown');
  expect(focused()).toContain('Wake');
  await press('End');
  expect(focused()).toBe('Delete');
  await press('ArrowDown');
  expect(focused()).toBe('Details');
  await press('ArrowUp');
  expect(focused()).toBe('Delete');
  await press('c');
  expect(focused()).toBe('Copy IP');
  await press('d');
  expect(focused()).toBe('Delete');
  await press('d');
  expect(focused()).toBe('Details');
  await press('Escape');
  expect(menu()).toBeNull();
  expect(document.activeElement).toBe(row());
});

test('a press beside it and a changed window close it', async () => {
  await rightClick();
  await doing(() => document.querySelector<HTMLElement>('[data-testid="menu-backdrop"]')?.click());
  expect(menu()).toBeNull();
  await rightClick();
  await doing(() => window.dispatchEvent(new Event('resize')));
  expect(menu()).toBeNull();
});

test('rows without actions, fields and selected text keep the menu of the browser', async () => {
  expect(await rightClick(document.querySelector('button[aria-label="plain"]'))).toBe(false);
  expect(await rightClick(document.querySelector('input'))).toBe(false);
  const title = [...document.querySelectorAll('span')].find((el) => el.textContent === 'laptop');
  if (title) getSelection()?.selectAllChildren(title);
  expect(await rightClick(title)).toBe(false);
  getSelection()?.removeAllRanges();
  expect(await rightClick(title)).toBe(true);
});

test.each(['Delete', 'Backspace'])('%s on a row does what its menu calls Delete', async (key) => {
  row()?.focus();
  await press(key);
  expect(calls).toEqual(['delete']);
  document.querySelector<HTMLElement>('input')?.focus();
  await press(key);
  expect(calls).toEqual(['delete']);
});

test('a row can open its menu with a click, and gets the focus back', async () => {
  const opener = document.querySelector<HTMLElement>('button[aria-label="opens"]');
  await doing(() => opener?.click());
  expect(entries().map(({ textContent }) => textContent)).toContain('Copy IP');
  await press('Escape');
  expect(menu()).toBeNull();
  expect(document.activeElement).toBe(opener);
});

test('a menu to pick from marks what is chosen and begins there', async () => {
  await doing(() => document.querySelector<HTMLElement>('button[aria-label="picks"]')?.click());
  expect(
    entries().map((entry) => [entry.getAttribute('role'), entry.getAttribute('aria-checked')]),
  ).toEqual([
    ['menuitemradio', 'false'],
    ['menuitemradio', 'true'],
  ]);
  expect(focused()).toBe('Turn 21 file');
  await press('ArrowUp');
  await doing(() => entries()[0]?.click());
  expect(calls).toEqual(['one']);
  expect(menu()).toBeNull();
});
