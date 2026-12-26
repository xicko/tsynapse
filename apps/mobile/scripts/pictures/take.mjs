import { Buffer } from 'node:buffer';
import { mkdir, writeFile } from 'node:fs/promises';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { parseArgs } from 'node:util';

import { chromium } from 'playwright-core';

import {
  answers,
  checkoutId,
  now,
  screenOfTerminal,
  shopId,
  timeZone,
} from '../../src/testing/pictured-home.ts';
import { serveExport } from '../serve-export.mjs';
import { finish } from './finish.mjs';

const app = fileURLToPath(new URL('../..', import.meta.url));
const themes = ['light', 'dark'];
const phone = { viewport: { width: 390, height: 844 }, width: 480, radius: 44 };
const window = { viewport: { width: 1280, height: 800 }, width: 1600, radius: 20 };
const patience = 60_000;
const pause = 700;

const openTerminal = (page) => page.getByRole('button', { name: /Tower/ }).first().click();

const views = {
  devices: { ...phone, path: '/devices', shows: 'Attic' },
  agent: { ...phone, path: `/agents/${checkoutId}`, shows: 'May I add it?' },
  notifications: { ...phone, path: '/notifications', shows: 'Garden club', isQuiet: true },
  terminal: {
    ...phone,
    path: '/terminal',
    shows: '91 total',
    isQuiet: true,
    arrange: openTerminal,
  },
  files: { ...phone, path: '/storage', shows: 'recipes.zip', isQuiet: true },
  desktop: { ...window, path: `/agents?project=${shopId}`, shows: 'Garden' },
};

async function answerSockets(page) {
  await page.routeWebSocket(/\/api\/v1\//, (socket) => {
    const say = (message) => setTimeout(() => socket.send(message), 50);
    const url = socket.url();
    if (url.includes('/events')) {
      say(JSON.stringify({ id: '0', type: 'ready', at: now, data: {} }));
    } else if (url.includes('/stream')) {
      const shown = Buffer.from(screenOfTerminal);
      say(JSON.stringify({ replay: { bytes: shown.length, complete: true, modes: '' } }));
      say(shown);
    } else if (url.endsWith('/live')) {
      say(JSON.stringify({ type: 'snapshot', blocks: [], ended: [] }));
    }
  });
}

async function whenStill(page) {
  let before = Buffer.alloc(0);
  for (const end = Date.now() + patience; Date.now() < end;) {
    const picture = await page.screenshot({ type: 'png' });
    if (picture.equals(before)) return picture;
    before = picture;
    await page.waitForTimeout(pause);
  }
  throw new Error('the page does not come to rest');
}

async function take(browser, origin, { viewport, path, shows, arrange }, theme) {
  const context = await browser.newContext({
    ...{ viewport, colorScheme: theme, deviceScaleFactor: 2 },
    ...{ locale: 'en-GB', timezoneId: timeZone, reducedMotion: 'reduce' },
  });
  const page = await context.newPage();
  const problems = [];
  page.on('pageerror', (error) => problems.push(String(error)));
  await page.clock.setFixedTime(now);
  await answerSockets(page);
  await page.goto(origin + path);
  await arrange?.(page);
  await page.getByText(shows).last().waitFor({ timeout: patience });
  await page.evaluate(() => document.activeElement?.blur());
  const picture = await whenStill(page);
  if (problems.length > 0) throw new Error(`${path} in ${theme}: ${problems[0]}`);
  await context.close();
  return picture;
}

async function main() {
  const { positionals, values } = parseArgs({
    allowPositionals: true,
    options: { to: { type: 'string', default: join(app, '..', '..', 'docs', 'pictures') } },
  });
  const wanted = positionals.length > 0 ? positionals : Object.keys(views);
  const unknown = wanted.find((name) => !views[name]);
  if (unknown)
    throw new Error(`there is no picture ${unknown}, only ${Object.keys(views).join(', ')}`);
  await mkdir(values.to, { recursive: true });
  const loud = await serveExport(join(app, 'dist'), answers);
  const quiet = await serveExport(join(app, 'dist'), {
    ...answers,
    '/agent-approvals': { items: [] },
  });
  const browser = await chromium.launch({ channel: 'chrome' });
  try {
    for (const name of wanted) {
      for (const theme of themes) {
        const view = views[name];
        const { origin } = view.isQuiet ? quiet : loud;
        const picture = await finish(browser, await take(browser, origin, view, theme), view);
        const file = join(values.to, `${name}-${theme}.webp`);
        await writeFile(file, picture);
        console.log(`${file} ${Math.round(picture.length / 1024)} KB`);
      }
    }
  } finally {
    await browser.close();
    loud.close();
    quiet.close();
  }
}

await main();
