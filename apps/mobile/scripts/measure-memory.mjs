import { resolve } from 'node:path';

import { sessionId } from '../src/testing/example-hub.ts';
import { longLists } from './long-lists.mjs';
import { openInWebKit } from './open-in-webkit.mjs';
import { serveExport } from './serve-export.mjs';

const root = resolve(process.argv[2] ?? 'dist');
const only = process.argv[3];
const tabs = ['Notifications', 'Agents', 'Notes', 'Files', 'Terminals', 'Schedules', 'Devices'];
const step = 400;
const pause = 40;
const mostSteps = 4_000;
const stillAtTheEnd = 60;
const column = 40;
const fewRounds = 2;
const manyRounds = 20;
const mostAtPeak = 400;
const mostGrowth = 1.15;
const streamed = { rounds: 60, events: 60, pause: 1_000 };

const { answers, write } = longLists();
const { origin, close } = await serveExport(root, answers);
const over = [];

function report(what, { now, peak, graphics, elements }, limits = {}) {
  const cells = [now, peak, graphics, elements].map((value) => String(value).padStart(9));
  console.log(what.padEnd(column) + cells.join(''));
  if (now > (limits.now ?? Infinity)) {
    over.push(`${what}: ${now} MB, at most ${Math.round(limits.now)} MB`);
  }
  if (peak > (limits.peak ?? Infinity)) {
    over.push(`${what}: a peak of ${peak} MB, at most ${limits.peak} MB`);
  }
}

async function readAll({ page }, list, direction) {
  const shown = page.locator(`[data-testid="${list}"]:not([inert] *)`);
  await shown.hover();
  const place = () =>
    shown.evaluate((node) => `${node.scrollHeight} ${Math.round(node.scrollTop)}`);
  let last = await place();
  let still = 0;
  for (let done = 0; done < mostSteps && still < stillAtTheEnd; done += 1) {
    await page.mouse.wheel(0, direction * step);
    await page.waitForTimeout(pause);
    const now = await place();
    still = now === last ? still + 1 : 0;
    last = now;
  }
}

async function leave(app, what) {
  await app.showTab('Devices');
  report(`${what}, left`, await app.size());
  report(`${what}, left and collected`, await app.sizeAtLast());
}

async function roundsThroughTabs(rounds) {
  const app = await openInWebKit(origin);
  if (rounds === fewRounds) report('start', await app.size());
  for (let round = 0; round < rounds; round += 1) {
    for (const name of tabs) await app.showTab(name);
  }
  const size = await app.sizeAtLast();
  await app.close();
  return size;
}

async function measureTabs() {
  const few = await roundsThroughTabs(fewRounds);
  report(`tabs, ${fewRounds} rounds, collected`, few);
  const many = await roundsThroughTabs(manyRounds);
  report(`tabs, ${manyRounds} rounds, collected`, many, { now: few.now * mostGrowth });
}

async function measureAlone(measure) {
  const app = await openInWebKit(origin);
  await measure(app);
  await app.close();
}

const lists = {
  async session(app) {
    await app.page.goto(`${origin}/agents/${sessionId}`);
    await app.page.waitForTimeout(3_500);
    report('agent session, opened', await app.size());
    await readAll(app, 'timeline', -1);
    report('agent session, 4,000 events read', await app.size(), { peak: mostAtPeak });
    await leave(app, 'agent session');
  },
  async stream(app) {
    await app.page.goto(`${origin}/agents/${sessionId}`);
    await app.page.waitForTimeout(3_500);
    for (let round = 1; round <= streamed.rounds; round += 1) {
      write(streamed.events);
      await app.page.waitForTimeout(streamed.pause);
      if (round % 20 === 0) {
        const written = round * streamed.events;
        report(`agent writes, ${written} events`, await app.size(), { peak: mostAtPeak });
      }
    }
    await leave(app, 'agent writes');
  },
  async notifications(app) {
    await app.showTab('Notifications');
    await readAll(app, 'feed-list', 1);
    report('1,000 notifications read', await app.size(), { peak: mostAtPeak });
    await leave(app, 'notifications');
  },
  async notes(app) {
    await app.showTab('Notes');
    await readAll(app, 'feed-list', -1);
    report('2,000 notes read', await app.size(), { peak: mostAtPeak });
    await leave(app, 'notes');
  },
};

console.log(
  ''.padEnd(column) +
    ['MB', 'peak', 'graphics', 'elements'].map((name) => name.padStart(9)).join(''),
);
try {
  if (!only || only === 'tabs') await measureTabs();
  for (const [name, measure] of Object.entries(lists)) {
    if (!only || only === name) await measureAlone(measure);
  }
} finally {
  close();
}
for (const line of over) console.error(line);
process.exitCode = over.length > 0 ? 1 : 0;
