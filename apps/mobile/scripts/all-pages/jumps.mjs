import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';

import { openPage, sizes } from './open-page.mjs';
import { empty, failed, good, late } from './rules.mjs';

const vitals = createRequire(import.meta.url)
  .resolve('web-vitals')
  .replace('.umd.cjs', '.iife.js');
const vitalsForPages = `${readFileSync(vitals, 'utf8')}; globalThis.webVitals = webVitals;`;
const watched = 8_000;
const fastest = 250;
const slowest = 2_450;
const lineOnEveryPage = '/agent-approvals';

const numberOf = (address) =>
  [...address].reduce((sum, letter) => (sum * 31 + letter.charCodeAt(0)) % (slowest - fastest), 7);
const orders = [
  { size: sizes.phone, waitOf: (address) => fastest + numberOf(address) },
  { size: sizes.window, waitOf: (address) => slowest - numberOf(address) },
];
const states = { late: good, 'late and empty': empty, 'late and failing': failed };

export const looksForJumps = Object.entries(states).flatMap(([state, rule]) =>
  orders.map((order) => ({ state, rule, ...order })),
);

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
      globalThis.jumped = { value, rating, jumps: entries.map(partsOf) };
    },
    { reportAllChanges: true },
  );
}

export async function measureJumps(browser, origin, one, { state, rule, size, waitOf }) {
  const answer = late(
    ({ path, search }) => (path === lineOnEveryPage ? 0 : waitOf(`${path}?${search}`)),
    (request) => (request.path === lineOnEveryPage ? good(request) : rule(request)),
  );
  const { page, problems } = await openPage(browser, origin, one, {
    size,
    rule: answer,
    beforeOpening: async (opened) => {
      await opened.addInitScript({ content: vitalsForPages });
      await opened.addInitScript(watchJumps);
    },
  });
  await page.waitForTimeout(watched);
  const jumped = await page.evaluate(() => globalThis.jumped);
  await page.close();
  const name = `${one.name} at ${size.width} px with answers that are ${state}`;
  if (!jumped) return [`${name} was not measured: ${problems.join(' ')}`];
  if (jumped.rating === 'good') return [];
  return [
    `${name} jumps by ${jumped.value.toFixed(3)}`,
    ...jumped.jumps.map(
      ({ after, value, parts }) => `    ${value.toFixed(3)} after ${after} ms: ${parts.join('; ')}`,
    ),
  ];
}
