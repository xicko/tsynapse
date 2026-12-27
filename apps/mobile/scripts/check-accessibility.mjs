import { resolve } from 'node:path';

import { chromium } from 'playwright-core';

import { readByAxe } from './accessibility/read-by-axe.mjs';
import { sheets } from './accessibility/sheets.mjs';
import { moveThroughTabs, pressTabThrough } from './accessibility/with-the-keyboard.mjs';
import { inTurns } from './all-pages/in-turns.mjs';
import { isShown, openPage, sizes } from './all-pages/open-page.mjs';
import { pages } from './all-pages/pages.mjs';
import { busyComputer, settles } from './all-pages/waits.mjs';
import { serveExport } from './serve-export.mjs';

const root = resolve(process.argv[2] ?? 'dist');
const chosen = process.argv[3]?.split(',');
const together = 4;
const settled = 1_200;
const changes = 500;
const opened = '[role="dialog"], [role="alertdialog"], [role="menu"]';
const nameOfTheApp = 'tsynapse';
const isAsked = (name) => !chosen || chosen.includes(name);

const { origin, close } = await serveExport(root);
const browser = await chromium.launch({ channel: 'chrome' });

async function visit(name, size, look) {
  const one = pages.find((page) => page.name === name);
  const { page } = await openPage(browser, origin, one, { size: sizes[size] });
  page.setDefaultTimeout(busyComputer);
  try {
    await isShown(page, one);
    await settles(page, settled);
    return await look(page);
  } catch (error) {
    if (error.name !== 'TimeoutError') throw error;
    return [`${name} (${size}): ${error.message.replaceAll(/\s*\n\s*/g, ' ')}`];
  } finally {
    await page.close();
  }
}

async function readInBothThemes(page, where) {
  const light = await readByAxe(page);
  await page.emulateMedia({ colorScheme: 'dark' });
  await settles(page, changes);
  const dark = await readByAxe(page, ['color-contrast']);
  await page.emulateMedia({ colorScheme: 'light' });
  return [
    ...light.map((problem) => `${where}: ${problem}`),
    ...dark.map((problem) => `${where} in the dark: ${problem}`),
  ];
}

const onPage = (name, size) => () =>
  visit(name, size, async (page) => {
    const where = `${name} (${size})`;
    const found = await readInBothThemes(page, where);
    if ((await page.title()) === nameOfTheApp) found.push(`${where}: the window has no title`);
    if (size === 'phone') return found;
    const byKeys = [...(await pressTabThrough(page)), ...(await moveThroughTabs(page))];
    return [...found, ...byKeys.map((problem) => `${where}: ${problem}`)];
  });

const onSheet =
  ({ on, button }) =>
  () =>
    visit(on, 'phone', async (page) => {
      const where = `${on}, "${button}"`;
      await page.getByRole('button', { name: button }).filter({ visible: true }).first().click();
      const sheet = page.locator(opened).filter({ visible: true }).last();
      await sheet.waitFor();
      await settles(page, changes);
      const isNamed = Boolean(await sheet.getAttribute('aria-label'));
      const unnamed = `${where}: this sheet has no name. Open it with BottomSheet from @tsynapse/ui`;
      return [...(await readInBothThemes(page, where)), ...(isNamed ? [] : [unnamed])];
    });

try {
  const tasks = [
    ...pages
      .filter(({ name }) => isAsked(name))
      .flatMap(({ name }) => Object.keys(sizes).map((size) => onPage(name, size))),
    ...sheets.filter(({ on }) => isAsked(on)).map(onSheet),
  ];
  const found = await inTurns(tasks, together);
  for (const line of [...new Set(found)].toSorted()) console.error(line);
  console.log(`${tasks.length} pages and sheets, ${found.length} problems`);
  if (found.length > 0) process.exitCode = 1;
} finally {
  await browser.close();
  close();
}
