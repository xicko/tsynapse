import { X } from '@tamagui/lucide-icons';

import { closeSheets } from '@/navigation/close-sheets';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';

import type { Entry } from './entry';
import { PaletteHost } from './palette-host';
import { usePaletteStore } from './palette-store';
import { useEntryGroups } from './use-entries';

jest.mock('./use-entries', () => ({ useEntryGroups: jest.fn() }));
jest.mock('@/navigation/close-sheets', () => ({ closeSheets: jest.fn() }));

const calls: string[] = [];
const entry = (label: string, part: Partial<Entry> = {}): Entry => ({
  id: label,
  kind: 'Page',
  label,
  icon: X,
  run: () => calls.push(label),
  ...part,
});
const entries = [
  entry('Devices'),
  entry('Wake pc', { blocked: 'It is on' }),
  entry('Dark', { staysHere: true }),
];
const groupsOf = jest.mocked(useEntryGroups);

let remove: () => Promise<void>;

const field = () => document.querySelector<HTMLInputElement>('[role="combobox"]');
const options = () => [...document.querySelectorAll<HTMLElement>('[role="option"]')];
const chosen = () => {
  const id = field()?.getAttribute('aria-activedescendant');
  return id ? document.getElementById(id)?.textContent : undefined;
};
const status = () => document.querySelector('[role="status"]')?.textContent;

async function press(key: string, keys: KeyboardEventInit = {}) {
  const target = document.activeElement ?? document.body;
  await doing(() => {
    for (const type of ['keydown', 'keyup']) {
      target.dispatchEvent(
        new KeyboardEvent(type, { key, ...keys, bubbles: true, cancelable: true }),
      );
    }
  });
}

const open = () => press('k', { ctrlKey: true });

beforeEach(async () => {
  calls.length = 0;
  jest.mocked(closeSheets).mockReset().mockResolvedValue();
  groupsOf.mockReturnValue({
    groups: [{ title: 'Pages', entries: entries.slice(0, 1) }, { entries: entries.slice(1) }],
    isPending: false,
    isMissing: false,
  });
  usePaletteStore.setState({ open: false, recent: [] });
  remove = await drawInBrowser(
    <>
      <button id="opener">Open</button>
      <PaletteHost />
    </>,
  );
  document.getElementById('opener')?.focus();
});

afterEach(() => remove());

test('Ctrl+K opens it with the focus in the field, and again closes it', async () => {
  await open();
  expect(document.activeElement).toBe(field());
  expect(options()).toHaveLength(3);
  await open();
  expect(field()).toBeNull();
  expect(document.activeElement?.id).toBe('opener');
});

test('the arrows choose and Enter runs, after open dialogs are gone', async () => {
  await open();
  expect(chosen()).toBe('Devices');
  await press('ArrowUp');
  expect(chosen()).toContain('Dark');
  await press('ArrowDown');
  await press('Enter');
  expect(calls).toEqual(['Devices']);
  expect(closeSheets).toHaveBeenCalledTimes(1);
  expect(field()).toBeNull();
  expect(usePaletteStore.getState().recent).toEqual(['Devices']);
});

test('what changes nothing on the page keeps the open dialog', async () => {
  await open();
  await doing(() => options()[2]?.click());
  expect(calls).toEqual(['Dark']);
  expect(closeSheets).not.toHaveBeenCalled();
});

test('what is not possible says why and stays', async () => {
  await open();
  await press('ArrowDown');
  expect(chosen()).toContain('It is on');
  await press('Enter');
  expect(calls).toEqual([]);
  expect(field()).not.toBeNull();
});

test('Escape and a press beside it close it', async () => {
  await open();
  await press('Escape');
  expect(field()).toBeNull();
  await open();
  await doing(() =>
    document.querySelector<HTMLElement>('[data-testid="palette-backdrop"]')?.click(),
  );
  expect(field()).toBeNull();
});

test.each([
  [true, false, 'Looking…'],
  [false, false, 'Nothing found'],
  [true, true, 'The hub did not answer. Some entries are missing.'],
])('without entries, pending %s and missing %s, it says %s', async (isPending, isMissing, says) => {
  groupsOf.mockReturnValue({ groups: [], isPending, isMissing });
  await open();
  expect(status()).toBe(says);
  await press('Enter');
  expect(calls).toEqual([]);
});
