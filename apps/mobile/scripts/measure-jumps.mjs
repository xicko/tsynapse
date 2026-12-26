import { resolve } from 'node:path';

import { chromium } from 'playwright-core';

import { answers, sessionId } from '../src/testing/example-hub.ts';
import { serveExport } from './serve-export.mjs';

const root = resolve(process.argv[2] ?? 'dist');
const only = process.argv[3];
const good = 0.05;
const watched = 8_000;
const fastest = 250;
const slowest = 2_450;
const sizes = [
  { width: 360, height: 800 },
  { width: 1280, height: 900 },
];
const pages = [
  '/agents',
  `/agents/${sessionId}`,
  `/agents/changes/${sessionId}`,
  '/agents/away',
  '/agents/left',
  '/agents/limits',
  '/agents/load',
  '/agents/start',
  '/copied',
  '/crons',
  '/devices',
  '/devices/phone',
  '/find',
  '/hub',
  '/message',
  '/nodes',
  '/notifications',
  '/settings',
  '/settings/agents',
  '/settings/skills',
  '/shell',
  '/storage',
  '/storage?tab=folders',
  '/terminal',
];

const numberOf = (path) =>
  [...path].reduce((sum, letter) => (sum * 31 + letter.charCodeAt(0)) % (slowest - fastest), 7);
const orders = [
  { order: 'one order', waitOf: (path) => fastest + numberOf(path) },
  { order: 'the other', waitOf: (path) => slowest - numberOf(path) },
];
const looks = sizes.flatMap((viewport) => orders.map((order) => ({ viewport, ...order })));

function watchJumps() {
  const nameOf = (node) => {
    const element = node instanceof Element ? node : node?.parentElement;
    const text = element?.getAttribute('aria-label') ?? element?.textContent;
    return text ? `"${text.slice(0, 50)}"` : 'something without words';
  };
  globalThis.jumps = [];
  new PerformanceObserver((list) => {
    for (const { startTime, value, sources } of list.getEntries()) {
      const parts = sources.map(({ node, previousRect, currentRect }) => {
        const [from, to] = [previousRect, currentRect].map(({ x, y }) => [x, y].map(Math.round));
        return `${nameOf(node)} from ${from} to ${to}`;
      });
      globalThis.jumps.push({ after: Math.round(startTime), value, parts });
    }
  }).observe({ type: 'layout-shift', buffered: true });
}

async function measure(browser, address, { viewport, order, waitOf }) {
  const page = await browser.newPage({ viewport });
  await page.addInitScript(watchJumps);
  await page.route('**/api/**', async (route) => {
    const { pathname } = new URL(route.request().url());
    await new Promise((done) => setTimeout(done, waitOf(pathname)));
    await route.continue().catch(() => undefined);
  });
  await page.goto(address);
  await page.waitForTimeout(watched);
  const jumps = await page.evaluate(() => globalThis.jumps);
  await page.close();
  const total = jumps.reduce((sum, { value }) => sum + value, 0);
  return { width: viewport.width, order, jumps, total };
}

const { origin, close } = await serveExport(root, answers);
const browser = await chromium.launch({ channel: 'chrome' });
try {
  for (const path of only ? [only] : pages) {
    const found = await Promise.all(
      looks.map((look) => measure(browser, `${origin}${path}`, look)),
    );
    console.log(`${found.map(({ total }) => total.toFixed(3)).join('  ')}  ${path}`);
    for (const { width, order, jumps } of found.filter(({ total }) => total > good)) {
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
