import assert from 'node:assert/strict';

import { sessionId } from '../../src/testing/example-hub.ts';
import { busyComputer } from '../all-pages/waits.mjs';
import { meetsTheHub } from './meets-the-hub.mjs';

const viewport = { width: 1440, height: 900 };
const step = 300;
const steps = 150;
const rounding = 3;
const drift = 60;
const settles = 700;
const lists = [
  { path: `/agents/${sessionId}`, testId: 'timeline', direction: -1, mostRows: 40 },
  { path: '/message', testId: 'feed-list', direction: -1, mostRows: 80 },
  { path: '/notifications', testId: 'feed-list', direction: 1, mostRows: 80 },
];

function watchRows(node) {
  const seen = { moved: 0, against: 0, mostRows: 0 };
  let before = new Map();
  const lookAsItIsPainted = () => {
    const { top, bottom } = node.getBoundingClientRect();
    const rows = [...node.querySelectorAll('[data-index]')];
    const places = new Map();
    for (const row of rows) {
      const place = row.getBoundingClientRect();
      if (row.style.position !== 'sticky' && place.bottom > top && place.top < bottom) {
        places.set(row, place.bottom - top);
      }
    }
    const [common] = [...places].filter(([row]) => before.has(row));
    const moved = common ? common[1] - before.get(common[0]) : 0;
    seen.moved += moved;
    seen.against = Math.max(seen.against, moved * window.readingDirection);
    seen.mostRows = Math.max(seen.mostRows, rows.length);
    before = places;
  };
  const painted = document.createElement('div');
  painted.style.cssText = 'position: fixed; top: 0; left: 0; height: 1px; visibility: hidden';
  document.body.append(painted);
  new ResizeObserver(lookAsItIsPainted).observe(painted);
  let width = 1;
  const everyFrame = () => {
    width = 3 - width;
    painted.style.width = `${width}px`;
    requestAnimationFrame(everyFrame);
  };
  window.seen = seen;
  everyFrame();
}

const hasRoom = ([testId, direction, room]) => {
  const node = document.querySelector(`[data-testid="${testId}"]`);
  const below = node.scrollHeight - node.clientHeight - node.scrollTop;
  return (direction < 0 ? node.scrollTop : below) > room;
};

async function openList(browser, origin, { path, testId }, prepare) {
  const page = await browser.newPage({ viewport });
  page.setDefaultTimeout(busyComputer);
  await prepare?.(page);
  await page.goto(`${origin}${path}`);
  const list = page.getByTestId(testId);
  await list.locator('[data-index]').first().waitFor();
  return { page, list };
}

const aboveItsEnd = (list) =>
  list.evaluate((node) => node.scrollHeight - node.clientHeight - node.scrollTop);

async function staysAtItsEnd(browser, origin, wanted) {
  const { page, list } = await openList(browser, origin, wanted);
  await page
    .getByRole('button', { name: /Show what to do$/ })
    .first()
    .waitFor();
  await page.waitForTimeout(settles);
  const left = await aboveItsEnd(list);
  assert.ok(left <= 1, `${wanted.path} is ${left} px above its end after a bar slid in`);
  await page.close();
}

async function keepsItsPlace(browser, origin, wanted) {
  const { path, testId, direction, mostRows } = wanted;
  const { page, list } = await openList(browser, origin, wanted, meetsTheHub);
  await page.waitForTimeout(settles);
  if (direction < 0) {
    const left = await aboveItsEnd(list);
    assert.ok(left <= 1, `${path} opens at its end, not ${left} px above`);
  }

  await page.evaluate((towards) => {
    window.readingDirection = towards;
  }, direction);
  await list.evaluate(watchRows);
  await list.hover();
  for (let done = 0; done < steps; done += 1) {
    await page.waitForFunction(hasRoom, [testId, direction, 2 * step]);
    await page.mouse.wheel(0, direction * step);
  }
  const read = -direction * steps * step;
  await page
    .waitForFunction(
      ([wanted, tolerated]) => Math.abs(window.seen.moved - wanted) <= tolerated,
      [read, drift],
      { timeout: busyComputer },
    )
    .catch(() => undefined);
  await page.waitForTimeout(settles);

  const seen = await page.evaluate(() => window.seen);
  assert.ok(seen.against <= rounding, `${path} jumps back by ${seen.against} px while it is read`);
  assert.ok(
    Math.abs(seen.moved - read) <= drift,
    `${path} moves by ${seen.moved} px when ${read} px are read`,
  );
  assert.ok(seen.mostRows <= mostRows, `${path} mounts ${seen.mostRows} rows at once`);
  await page.close();
}

export async function checkPlaces(browser, origin) {
  const fromTheEnd = lists.filter(({ direction }) => direction < 0);
  await Promise.all(fromTheEnd.map((list) => staysAtItsEnd(browser, origin, list)));
  for (const list of lists) await keepsItsPlace(browser, origin, list);
}
