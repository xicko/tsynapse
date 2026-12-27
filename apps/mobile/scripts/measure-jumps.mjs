import { readFile } from 'node:fs/promises';
import { createRequire } from 'node:module';
import { resolve } from 'node:path';

import { chromium } from 'playwright-core';

import { openPage, sizes } from './all-pages/open-page.mjs';
import { pages } from './all-pages/pages.mjs';
import { late } from './all-pages/rules.mjs';
import { serveExport } from './serve-export.mjs';

const root = resolve(process.argv[2] ?? 'dist');
const only = process.argv[3];
const vitals = createRequire(import.meta.url)
  .resolve('web-vitals')
  .replace('.umd.cjs', '.iife.js');
const vitalsForPages = `${await readFile(vitals, 'utf8')}; globalThis.webVitals = webVitals;`;
const watched = 8_000;
const fastest = 250;
const slowest = 2_450;
const numberOf = (path) =>
  [...path].reduce((sum, letter) => (sum * 31 + letter.charCodeAt(0)) % (slowest - fastest), 7);
const orders = [
  { order: 'one order', waitOf: (path) => fastest + numberOf(path) },
  { order: 'the other', waitOf: (path) => slowest - numberOf(path) },
];
const lineOnEveryPage = '/agent-approvals';
const looks = Object.values(sizes).flatMap((size) => orders.map((order) => ({ size, ...order })));

function watchJumps() {
  const nameOf = (node) => {
    const element = node instanceof Element ? node : node?.parentElement;
    const text = element?.getAttribute('aria-label') ?? element?.textContent;
    return text ? `"${text.slice(0, 50)}"` : 'something without words';
  };
  const partsOf = ({ startTime, value, sources }) => ({
    after: Math.round(startTime),
    value,
    parts: sources.map(({ node, previousRect, currentRect }) => {
      const [from, to] = [previousRect, currentRect].map(({ x, y }) => [x, y].map(Math.round));
      return `${nameOf(node)} from ${from} to ${to}`;
    }),
  });
  globalThis.webVitals.onCLS(
    ({ value, rating, entries }) => {
      globalThis.worst = { value, rating, jumps: entries.map(partsOf) };
    },
    { reportAllChanges: true },
  );
}

async function measure(browser, origin, one, { size, order, waitOf }) {
  const { page, problems } = await openPage(browser, origin, one, {
    size,
    rule: late(({ path, search }) => (path === lineOnEveryPage ? 0 : waitOf(`${path}?${search}`))),
    beforeOpening: async (page) => {
      await page.addInitScript({ content: vitalsForPages });
      await page.addInitScript(watchJumps);
    },
  });
  await page.waitForTimeout(watched);
  const worst = await page.evaluate(() => globalThis.worst);
  await page.close();
  if (!worst) throw new Error(`${one.name} was not measured. ${problems.join(' ')}`);
  return { width: size.width, order, ...worst };
}

const { origin, close } = await serveExport(root);
const browser = await chromium.launch({ channel: 'chrome' });
try {
  for (const one of only ? pages.filter(({ name }) => name === only) : pages) {
    const found = await Promise.all(looks.map((look) => measure(browser, origin, one, look)));
    console.log(`${found.map(({ value }) => value.toFixed(3)).join('  ')}  ${one.name}`);
    for (const { width, order, jumps } of found.filter(({ rating }) => rating !== 'good')) {
      process.exitCode = 1;
      console.log(`    ${width} px, answers in ${order}`);
      for (const { after, value, parts } of jumps) {
        console.log(`        ${value.toFixed(3)} after ${after} ms: ${parts.join('; ')}`);
      }
    }
  }
} finally {
  await browser.close();
  close();
}
