import assert from 'node:assert/strict';

import { answers, sessionId } from '../../src/testing/example-hub.ts';

const width = 360;
const heights = [780, 480];
const fades = 600;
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

async function staysInView(part, height, where) {
  const { y, height: tall } = await part.boundingBox();
  assert.ok(
    y >= 0 && y + tall <= height,
    `${where} at ${width} x ${height} is at ${Math.round(y)} to ${Math.round(y + tall)}`,
  );
}

export async function checkField(browser, origin) {
  for (const height of heights) {
    const page = await browser.newPage({ viewport: { width, height } });
    await page.goto(`${origin}/agents/${sessionId}`);
    const shown = (role, name) => page.getByRole(role, { name }).filter({ visible: true }).first();
    const field = shown('textbox', 'Message to the agent');
    await field.fill(words.repeat(8));
    await shown('button', /^Review the request/).waitFor();
    await shown('button', /^Show the tasks/).click();
    await shown('button', /^Show the details/).click();
    await page.waitForTimeout(fades);
    await staysInView(field, height, 'the message field');
    await staysInView(shown('button', 'Send the message'), height, 'the send button');
    await staysInView(shown('button', /^Hide the tasks/), height, 'the line of the tasks');
    await page.close();
  }
}
