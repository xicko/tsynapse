import { resolve } from 'node:path';

import { chromium } from 'playwright-core';

import { answers } from '../src/testing/example-hub.ts';
import { needlessScrolling } from './scrolling/needless.mjs';
import { checkScrollbar } from './scrolling/scrollbar.mjs';
import { serveExport } from './serve-export.mjs';

const root = resolve(process.argv[2] ?? 'dist');
const { origin, close } = await serveExport(root, answers);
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
} finally {
  await browser.close();
  close();
}
