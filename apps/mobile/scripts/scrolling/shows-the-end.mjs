import assert from 'node:assert/strict';

import { busyComputer } from '../all-pages/waits.mjs';
import { sessionId } from '../../src/testing/example-hub.ts';

const width = 390;
const tall = 844;
const low = 480;
const framesAtRest = 45;
const leastOnATallPage = 100;
const mostOnALowPage = 16;

function endAtRest(list, wanted) {
  return new Promise((resolve) => {
    let last;
    let same = 0;
    const look = () => {
      const rows = list.querySelectorAll('[data-index]');
      const { bottom } = rows[rows.length - 1].getBoundingClientRect();
      const empty = Math.round(list.getBoundingClientRect().bottom - bottom);
      const above = Math.round(list.scrollHeight - list.clientHeight - list.scrollTop);
      const now = `${empty} ${above}`;
      same = now === last ? same + 1 : 0;
      last = now;
      if (same === wanted) resolve({ empty, above });
      else requestAnimationFrame(look);
    };
    look();
  });
}

export async function checkEnd(browser, origin) {
  const page = await browser.newPage({ viewport: { width, height: tall } });
  page.setDefaultTimeout(busyComputer);
  await page.goto(`${origin}/agents/${sessionId}`);
  const list = page.getByTestId('timeline');
  await list.locator('[data-index]').first().waitFor();
  await page
    .getByRole('button', { name: /^No connection/ })
    .first()
    .waitFor();
  for (const height of [tall, low, tall]) {
    await page.setViewportSize({ width, height });
    const { empty, above } = await list.evaluate(endAtRest, framesAtRest);
    assert.ok(above <= 1, `the conversation is ${above} px above its end at ${height} px`);
    assert.ok(
      height === low ? empty <= mostOnALowPage : empty >= leastOnATallPage,
      `${empty} px are empty below the conversation at ${height} px`,
    );
  }
  await page.close();
}
