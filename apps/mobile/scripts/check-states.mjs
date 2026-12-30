import { availableParallelism } from 'node:os';
import { resolve } from 'node:path';

import { chromium } from 'playwright-core';

import { galleryPages } from './all-pages/gallery.mjs';
import { inTurns } from './all-pages/in-turns.mjs';
import { looksForJumps, measureJumps } from './all-pages/jumps.mjs';
import { isShown, openPage } from './all-pages/open-page.mjs';
import { pages } from './all-pages/pages.mjs';
import { failed, only } from './all-pages/rules.mjs';
import { withoutHurry } from './all-pages/without-hurry.mjs';
import { serveExport } from './serve-export.mjs';

const root = resolve(process.argv[2] ?? 'dist');
const chosen = process.argv[3];
const together = Math.max(4, Math.floor(availableParallelism() / 2));
const settled = 2_000;
const longest = 8_000;
const pause = 250;
const mostTries = 12;
const saidSo = /did not (load|answer)|could not|is (not known|unknown)/i;
const leftOut = { devices: ['/agent-sessions'] };

const time = /\d+(:\d\d)+|\d+ (s|min|h|d)\b/g;
const linesOf = async (page) => {
  const text = await page.locator('body').innerText();
  return new Set(text.split('\n').map((line) => line.trim().replace(time, 'a time')));
};

async function lostWithoutAWord(page, known) {
  let lost = [];
  for (let waited = 0; waited < longest; waited += pause) {
    const lines = await linesOf(page);
    lost = [...known.difference(lines)];
    const isSaid = [...lines.difference(known)].some((line) => saidSo.test(line));
    if (isSaid || lost.length === 0) return [];
    await page.waitForTimeout(pause);
  }
  return lost;
}

async function whole(browser, origin, one, options) {
  const { page, asked } = await openPage(browser, origin, one, options);
  await isShown(page, one);
  await page.waitForTimeout(settled);
  const lines = await linesOf(page);
  await page.close();
  return { lines, asked };
}

async function visits(browser, origin, one) {
  const first = await whole(browser, origin, one);
  const second = await whole(browser, origin, one);
  const lines = first.lines.intersection(second.lines);
  const asked = [...first.asked].filter((operation) => !leftOut[one.name]?.includes(operation));
  return asked.map((operation) => ({ one, operation, lines }));
}

async function withoutOne(browser, origin, { one, operation, lines }, options) {
  const tries = new Map();
  const fails = ({ path, search }) => {
    const address = `${path}?${search}`;
    tries.set(address, (tries.get(address) ?? 0) + 1);
    return failed();
  };
  const { page, problems } = await openPage(browser, origin, one, {
    rule: only(operation, fails),
    ...options,
  });
  const lost = await lostWithoutAWord(page, lines);
  await page.close();
  const name = `${one.name} without ${operation}`;
  const most = Math.max(0, ...tries.values());
  return [
    ...(lost.length > 0 ? [`${name} loses without a word: ${lost.slice(0, 3).join(' | ')}`] : []),
    ...(most > mostTries ? [`${name} asks ${most} times for the same`] : []),
    ...problems.map((message) => `${name} breaks: ${message}`),
  ];
}

async function withoutOneInPeace(browser, origin, pair) {
  const { lines } = await whole(browser, origin, pair.one, withoutHurry);
  const known = { ...pair, lines: pair.lines.intersection(lines) };
  return withoutOne(browser, origin, known, withoutHurry);
}

async function wrongTwice(all, tryOne, tryInPeace) {
  const tryAll = (some, atOnce, look) =>
    inTurns(
      some.map((one) => async () => {
        const wrong = await look(one);
        return wrong.length > 0 ? [{ one, wrong }] : [];
      }),
      atOnce,
    );
  const doubtful = await tryAll(all, together, tryOne);
  const again = await tryAll(
    doubtful.map(({ one }) => one),
    1,
    tryInPeace,
  );
  return again.map(({ wrong }) => wrong);
}

const { origin, close } = await serveExport(root);
const browser = await chromium.launch({ channel: 'chrome' });
try {
  const asked = pages.filter((one) =>
    chosen ? chosen.split(',').includes(one.name) : !galleryPages.includes(one),
  );
  const pairs = await inTurns(
    asked.map((one) => () => visits(browser, origin, one)),
    together,
  );
  const silent = await wrongTwice(
    pairs,
    (pair) => withoutOne(browser, origin, pair),
    (pair) => withoutOneInPeace(browser, origin, pair),
  );
  const looks = asked.flatMap((one) => looksForJumps.map((look) => ({ one, look })));
  const measure = ({ one, look }) => measureJumps(browser, origin, one, look);
  const jumping = await wrongTwice(looks, measure, measure);
  for (const line of [...silent, ...jumping].flat()) console.error(line);
  console.log(`${pairs.length} pairs of a page and an answer, ${silent.length} of them are wrong`);
  console.log(`${looks.length} pages with late answers, ${jumping.length} of them jump`);
  if (silent.length + jumping.length > 0) process.exitCode = 1;
} finally {
  await browser.close();
  close();
}
