import { readFileSync } from 'node:fs';

import { settles } from '../all-pages/waits.mjs';

const moves = 500;
const opened = '[role="dialog"], [role="alertdialog"], [role="menu"]';
const list = new URL('../../src/sheets/app-sheets.tsx', import.meta.url);

export const knownSheets = Array.from(
  readFileSync(list, 'utf8').matchAll(/^ {2}'([\w-]+)': \w+,$/gm),
  ([, name]) => name,
);

export const wayTo = ({ on, menuOf, key, button = [] }) =>
  [
    on,
    ...[menuOf, key, button]
      .flat()
      .filter(Boolean)
      .map((name) => name.last ?? name),
  ].join(' > ');

const pressed = ['button', 'menuitem', 'menuitemradio', 'combobox', 'tab', 'checkbox'];

function find(page, name) {
  const found = pressed
    .map((role) => page.getByRole(role, { name: name.last ?? name }))
    .reduce((one, other) => one.or(other))
    .filter({ visible: true });
  return name.last ? found.last() : found.first();
}

export async function openSheet(page, { menuOf, key, button = [] }) {
  if (key) await page.keyboard.press(key);
  if (menuOf) {
    const words = page.getByText(menuOf).filter({ visible: true }).first();
    await words.scrollIntoViewIfNeeded();
    await settles(page, moves);
    await words.click({ button: 'right', position: { x: 4, y: 4 } });
  }
  for (const name of [button].flat()) {
    await find(page, name).click();
    await settles(page, moves);
  }
  const sheet = page.locator(opened).filter({ visible: true }).last();
  await sheet.waitFor();
  await settles(page, moves);
  return sheet;
}

export const nameOfSheet = async (sheet) =>
  (await sheet.getAttribute('data-testid'))?.replace(/-window$/, '');
