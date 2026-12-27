import { resolve } from 'node:path';

import { chromium } from 'playwright-core';

import { answers } from '../src/testing/example-hub.ts';
import { longLists } from './long-lists.mjs';
import { checkField, crowded } from './scrolling/keeps-its-field.mjs';
import { checkPlaces } from './scrolling/keeps-its-place.mjs';
import { checkWrongField } from './scrolling/leads-to-what-is-wrong.mjs';
import { needlessScrolling } from './scrolling/needless.mjs';
import { checkScrollbar } from './scrolling/scrollbar.mjs';
import { checkEnd } from './scrolling/shows-the-end.mjs';
import { serveExport } from './serve-export.mjs';
import { checkMenus } from './windows/menus-above-sheets.mjs';

const root = resolve(process.argv[2] ?? 'dist');
const { origin, close } = await serveExport(root, answers);
const long = await serveExport(root, longLists().answers);
const crowd = await serveExport(root, crowded);
const browser = await chromium.launch({
  channel: 'chrome',
  ignoreDefaultArgs: ['--hide-scrollbars'],
  args: ['--disable-features=OverlayScrollbar'],
});

try {
  const found = await needlessScrolling(browser, origin);
  for (const problem of found) console.error(problem);
  if (found.length > 0) process.exitCode = 1;
  await checkScrollbar(browser, origin);
  await checkPlaces(browser, long.origin);
  await checkEnd(browser, origin);
  await checkField(browser, { usual: origin, crowd: crowd.origin });
  await checkMenus(browser, origin);
  await checkWrongField(browser, origin);
} finally {
  await browser.close();
  close();
  long.close();
  crowd.close();
}
