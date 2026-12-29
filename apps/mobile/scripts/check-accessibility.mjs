import { availableParallelism } from 'node:os';
import { resolve } from 'node:path';

import { chromium } from 'playwright-core';

import { busySessions, readLostParts } from './accessibility/busy-session.mjs';
import {
  highPhone,
  readButtonsWithoutRoom,
  showsWords,
  withLongWordsInLargeLetters,
} from './accessibility/large-letters.mjs';
import { knownSheets, nameOfSheet, openSheet, wayTo } from './accessibility/open-sheet.mjs';
import { readByAxe } from './accessibility/read-by-axe.mjs';
import { readTheOrder, readTheParts } from './accessibility/reading-order.mjs';
import { onlyOnPhones, sheets } from './accessibility/sheets.mjs';
import { moveThroughTabs, pressTabThrough } from './accessibility/with-the-keyboard.mjs';
import { inTurns } from './all-pages/in-turns.mjs';
import { isShown, openPage, sizes } from './all-pages/open-page.mjs';
import { pages } from './all-pages/pages.mjs';
import { busyComputer, settles } from './all-pages/waits.mjs';
import { serveExport } from './serve-export.mjs';

const root = resolve(process.argv[2] ?? 'dist');
const chosen = process.argv[3]?.split(',');
const together = Math.max(4, Math.floor(availableParallelism() / 2));
const settled = 1_200;
const changes = 500;
const nameOfTheApp = 'tsynapse';
const openedSheets = new Set();
const isAsked = (name) => !chosen || chosen.includes(name);

const { origin, close } = await serveExport(root);
const browser = await chromium.launch({ channel: 'chrome' });

async function visit(name, size, look, { waits = isShown, ...options } = {}) {
  const one = pages.find((page) => page.name === name);
  const { page } = await openPage(browser, origin, one, { size: sizes[size], ...options });
  page.setDefaultTimeout(busyComputer);
  try {
    await waits(page, one);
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
  const light = [...(await readByAxe(page)), ...(await readTheOrder(page))];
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
    const found = [
      ...(await readInBothThemes(page, where)),
      ...(await readTheParts(page)).map((problem) => `${where}: ${problem}`),
    ];
    if ((await page.title()) === nameOfTheApp) found.push(`${where}: the window has no title`);
    if (size === 'phone') return found;
    const byKeys = [...(await pressTabThrough(page)), ...(await moveThroughTabs(page))];
    return [...found, ...byKeys.map((problem) => `${where}: ${problem}`)];
  });

const inLargeLetters = (name) => () =>
  visit(
    name,
    'phone',
    async (page) => {
      const where = `${name} (phone, letters at 200 %, Mongolian)`;
      return (await readButtonsWithoutRoom(page)).map((problem) => `${where}: ${problem}`);
    },
    { size: highPhone, waits: showsWords, beforeOpening: withLongWordsInLargeLetters },
  );

const inBusySession = (session) => () =>
  visit(
    'agent',
    'phone',
    async (page) =>
      (await readLostParts(page, session)).map((problem) => `${session.where}: ${problem}`),
    { waits: showsWords, ...session.options },
  );

const onSheet = (way) => () =>
  visit(
    way.on,
    way.size ?? 'phone',
    async (page) => {
      const where = wayTo(way);
      const sheet = await openSheet(page, way);
      openedSheets.add(await nameOfSheet(sheet));
      const isNamed = Boolean(await sheet.getAttribute('aria-label'));
      const unnamed = `${where}: this sheet has no name. Open it with BottomSheet from @tsynapse/ui`;
      return [...(await readInBothThemes(page, where)), ...(isNamed ? [] : [unnamed])];
    },
    { rule: way.rule },
  );

const neverOpened = () =>
  knownSheets
    .filter((name) => !openedSheets.has(name) && !onlyOnPhones[name])
    .map((name) => `${name}: no way in accessibility/sheets.mjs opens this sheet`);

try {
  const tasks = [
    ...pages
      .filter(({ name }) => isAsked(name))
      .flatMap(({ name }) => [
        ...Object.keys(sizes).map((size) => onPage(name, size)),
        inLargeLetters(name),
      ]),
    ...(isAsked('agent') ? busySessions.map(inBusySession) : []),
    ...sheets.filter(({ on }) => isAsked(on)).map(onSheet),
  ];
  const found = [...(await inTurns(tasks, together)), ...(chosen ? [] : neverOpened())];
  for (const line of [...new Set(found)].toSorted()) console.error(line);
  console.log(`${tasks.length} pages and sheets, ${found.length} problems`);
  if (found.length > 0) process.exitCode = 1;
} finally {
  await browser.close();
  close();
}
