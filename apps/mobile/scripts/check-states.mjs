import { resolve } from 'node:path';

import { chromium } from 'playwright-core';

import { isShown, openPage } from './all-pages/open-page.mjs';
import { pages } from './all-pages/pages.mjs';
import { failed, only } from './all-pages/rules.mjs';
import { serveExport } from './serve-export.mjs';

const root = resolve(process.argv[2] ?? 'dist');
const chosen = process.argv[3];
const together = 4;
const settled = 2_000;
const longest = 8_000;
const pause = 250;
const mostTries = 12;
const saidSo = /did not (load|answer)|could not|is (not known|unknown)/i;
const leftOut = { devices: ['/agent-sessions', '/nodes'] };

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

async function whole(browser, origin, one) {
  const { page, asked } = await openPage(browser, origin, one);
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

async function withoutOne(browser, origin, { one, operation, lines }) {
  let tries = 0;
  const fails = () => {
    tries += 1;
    return failed();
  };
  const { page, problems } = await openPage(browser, origin, one, {
    rule: only(operation, fails),
  });
  const lost = await lostWithoutAWord(page, lines);
  await page.close();
  const name = `${one.name} without ${operation}`;
  return [
    ...(lost.length > 0 ? [`${name} loses without a word: ${lost.slice(0, 3).join(' | ')}`] : []),
    ...(tries > mostTries ? [`${name} asks ${tries} times`] : []),
    ...problems.map((message) => `${name} breaks: ${message}`),
  ];
}

async function inTurns(tasks, atOnce) {
  const left = [...tasks];
  const found = [];
  const work = async () => {
    for (let task = left.shift(); task; task = left.shift()) found.push(...(await task()));
  };
  await Promise.all(Array.from({ length: atOnce }, work));
  return found;
}

const { origin, close } = await serveExport(root);
const browser = await chromium.launch({ channel: 'chrome' });
try {
  const asked = pages.filter(({ name }) => !chosen || chosen.split(',').includes(name));
  const tryAll = async (pairs, atOnce) =>
    inTurns(
      pairs.map((pair) => async () => {
        const wrong = await withoutOne(browser, origin, pair);
        return wrong.length > 0 ? [{ pair, wrong }] : [];
      }),
      atOnce,
    );
  const pairs = await inTurns(
    asked.map((one) => () => visits(browser, origin, one)),
    together,
  );
  const doubtful = await tryAll(pairs, together);
  const again = await tryAll(
    doubtful.map(({ pair }) => pair),
    1,
  );
  const found = again.flatMap(({ wrong }) => wrong);
  for (const line of found.toSorted()) console.error(line);
  console.log(`${pairs.length} pairs of a page and an answer, ${found.length} of them are wrong`);
  if (found.length > 0) process.exitCode = 1;
} finally {
  await browser.close();
  close();
}
