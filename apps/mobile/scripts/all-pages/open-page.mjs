import { now } from '../../src/testing/every-answer/index.ts';
import { meetsTheHub } from '../scrolling/meets-the-hub.mjs';
import { fullAnswer, operationOf } from './answers.mjs';
import { speaksOnTheDevice } from './own-voice.mjs';
import { good } from './rules.mjs';

export const sizes = {
  phone: { width: 360, height: 800 },
  window: { width: 1280, height: 900 },
};

const prefix = '/api/v1';

export async function openPage(browser, origin, { path }, options = {}) {
  const { size = sizes.phone, theme = 'light', rule = good, hasEvents = true, context } = options;
  const page = await browser.newPage({
    viewport: size,
    colorScheme: theme,
    locale: 'en-GB',
    timezoneId: 'UTC',
    ...context,
  });
  const asked = new Set();
  const problems = [];
  let isFound = false;
  page.on('pageerror', ({ message }) => problems.push(message));
  await page.clock.install({ time: now });
  if (hasEvents) await meetsTheHub(page);
  else await page.routeWebSocket(/\/api\/v1\//, (socket) => socket.close());
  await page.route(`**${prefix}/**`, async (route) => {
    const { pathname, searchParams } = new URL(route.request().url());
    const request = { path: pathname.replace(prefix, ''), method: route.request().method() };
    const operation = operationOf(request.path, request.method);
    const isSearchForHub = operation === '/me' || (operation === '/settings' && !isFound);
    if (operation === '/settings') isFound = true;
    asked.add(operation ?? request.path);
    const decide = isSearchForHub ? fullAnswer : rule;
    const answer = await decide({ ...request, operation, search: searchParams });
    const sent = answer ? route.fulfill(answer) : route.abort();
    await sent.catch(() => undefined);
  });
  await page.addInitScript(speaksOnTheDevice);
  await options.beforeOpening?.(page);
  await page.goto(origin + path);
  return { page, asked, problems };
}

export const isShown = (page, { shows }) =>
  page.getByText(shows).filter({ visible: true }).first().waitFor();
