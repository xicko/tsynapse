import assert from 'node:assert/strict';

import { answers, sessionId } from '../../src/testing/example-hub.ts';
import { busyComputer } from '../all-pages/waits.mjs';

const width = 360;
const heights = [780, 480, 440, 400];
const framesAtRest = 45;
const at = '2026-01-02T03:04:05Z';
const words = 'Look at the cart, then write a test for the discount that is counted twice. ';
const path = `/agent-sessions/${sessionId}`;

const many = (count, create) => Array.from({ length: count }, (_, index) => create(index));

const tasks = {
  done: 0,
  total: 12,
  now: words,
  items: many(12, () => ({ text: words, state: 'pending' })),
};

const queue = many(8, (index) => ({
  id: `01940000-0000-7000-8000-${String(index).padStart(12, '0')}`,
  text: words,
  createdBy: 'phone',
  createdAt: at,
  afterTurn: true,
  revision: 1,
}));

const approval = {
  id: '01940000-0000-7000-8000-000000000099',
  sessionId,
  tool: 'Bash',
  status: 'pending',
  summary: words,
  createdAt: at,
  expiresAt: '2099-01-02T03:04:05Z',
};

const session = { ...answers[path], state: 'waiting', begunPolicy: 'ask', tasks };

export const crowded = {
  ...answers,
  '/agent-sessions': { items: [session] },
  [path]: session,
  [`${path}/messages`]: { items: queue },
  '/agent-approvals': { items: [approval] },
};

export async function placesAtRest(page, parts) {
  const handles = await Promise.all(parts.map((part) => part.elementHandle()));
  return page.evaluate(
    ([elements, wanted]) =>
      new Promise((resolve) => {
        let last;
        let same = 0;
        const look = () => {
          const places = elements.map((one) => {
            const { top, bottom } = one.getBoundingClientRect();
            return [Math.round(top), Math.round(bottom)];
          });
          same = String(places) === last ? same + 1 : 0;
          last = String(places);
          if (same === wanted) resolve(places);
          else requestAnimationFrame(look);
        };
        look();
      }),
    [handles, framesAtRest],
  );
}

async function checkPage({ browser, origin, height, isCrowded }) {
  const kind = isCrowded ? 'a crowded page' : 'a page';
  const page = await browser.newPage({ viewport: { width, height } });
  page.setDefaultTimeout(busyComputer);
  await page.goto(`${origin}/agents/${sessionId}`);
  const shown = (role, name) => page.getByRole(role, { name }).filter({ visible: true }).first();
  const field = shown('textbox', 'Message to the agent');
  const send = shown('button', 'Send the message');
  await field.fill(words.repeat(8));
  if (isCrowded) {
    await shown('button', /^Review the request/).waitFor();
    await shown('button', /^Show the details/).click();
    await shown('button', /^Show the tasks/).click();
  }
  const parts = { 'the message field': field, 'the send button': send };
  if (isCrowded) parts['the line of the tasks'] = shown('button', /^Hide the tasks/);
  const check = async (when) => {
    const places = await placesAtRest(page, Object.values(parts));
    for (const [index, name] of Object.keys(parts).entries()) {
      const [top, bottom] = places[index];
      assert.ok(
        top >= 0 && bottom <= height,
        `${name} of ${kind} ${when} at ${width} x ${height} is at ${top} to ${bottom}`,
      );
    }
  };
  await check('at first');
  await shown('button', /^No connection/).waitFor();
  await check('without the hub');
  await page.close();
}

export async function checkField(browser, { usual, crowd }) {
  for (const height of heights) {
    await Promise.all([
      checkPage({ browser, origin: usual, height, isCrowded: false }),
      checkPage({ browser, origin: crowd, height, isCrowded: true }),
    ]);
  }
}
