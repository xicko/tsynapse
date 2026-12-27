import assert from 'node:assert/strict';

import { busyComputer } from '../all-pages/waits.mjs';
import { meetsTheHub } from './meets-the-hub.mjs';

const viewport = { width: 1440, height: 700 };
const quiet = 500;
const exactly = 2;
const whileHeightsAreEstimated = 8;
const list = '[data-testid="feed-list"]';
const bar = '[data-scrollbar="y"]:not([data-leaves])';

async function settlesAt(thumb, place, message, tolerated = exactly) {
  const deadline = Date.now() + busyComputer;
  let distance;
  do {
    distance = Math.abs((await thumb()).y - place);
    if (distance < tolerated) return;
    await new Promise((resolve) => setTimeout(resolve, 20));
  } while (Date.now() < deadline);
  assert.fail(`${message}, but it is ${Math.round(distance)} px away`);
}

async function hasFullHeight(page) {
  await page.waitForFunction(
    ([wanted, wait]) => {
      const node = document.querySelector(wanted);
      const { fullHeight, since } = node.dataset;
      if (fullHeight !== String(node.scrollHeight)) {
        node.dataset.fullHeight = node.scrollHeight;
        node.dataset.since = performance.now();
        return false;
      }
      return node.scrollHeight > 2 * node.clientHeight && performance.now() - since > wait;
    },
    [list, quiet],
  );
}

async function openList(browser, origin, path, options = {}) {
  const page = await browser.newPage({ viewport, ...options });
  page.setDefaultTimeout(busyComputer);
  await meetsTheHub(page);
  await page.goto(`${origin}${path}`);
  await page.locator(list).waitFor();
  await hasFullHeight(page);
  const { x, y, width, height } = await page.locator(list).boundingBox();
  return {
    page,
    middle: y + height / 2,
    inside: x + width / 2,
    edge: x + width - 6,
    position: () => page.locator(list).evaluate((node) => Math.round(node.scrollTop)),
    contentWidth: () => page.locator(list).evaluate((node) => node.clientWidth),
    thumb: () => page.locator(`${bar} > div`).boundingBox(),
  };
}

async function takeThumb({ page, edge, thumb }) {
  const { y, height } = await thumb();
  const from = y + height / 2;
  await page.mouse.move(edge, from);
  await page.mouse.down();
  return { from, drag: (distance) => page.mouse.move(edge, from + distance, { steps: 5 }) };
}

async function followsThePointer(browser, origin) {
  const opened = await openList(browser, origin, '/notifications');
  const { page, middle, inside, edge, position, contentWidth, thumb } = opened;
  const width = await contentWidth();
  await page.mouse.move(inside, middle);
  assert.equal(await page.locator(bar).count(), 0, 'nothing shows before it is needed');

  await page.mouse.wheel(0, 200);
  await page.locator(bar).waitFor();
  await page.locator(bar).waitFor({ state: 'detached' });

  await page.mouse.move(edge, middle);
  await page.locator(bar).waitFor();
  assert.equal(await contentWidth(), width, 'the scrollbar takes no room');

  const before = { place: (await thumb()).y, position: await position() };
  const { drag } = await takeThumb(opened);
  await drag(100);
  assert.ok((await position()) > before.position, 'a drag down scrolls down');
  await settlesAt(thumb, before.place + 100, 'the thumb follows the pointer');
  await page.mouse.up();

  const dragged = await position();
  await page.mouse.wheel(0, 50);
  await page.waitForFunction(
    ([wanted, last]) => document.querySelector(wanted).scrollTop > last,
    [list, dragged],
  );

  const above = (await thumb()).y - 20;
  const wheeled = await position();
  await page.mouse.click(edge, above);
  await page.waitForFunction(
    ([wanted, last]) => document.querySelector(wanted).scrollTop < last,
    [list, wheeled],
  );

  await page.mouse.move(inside, middle);
  await page.locator(bar).waitFor({ state: 'detached' });
}

async function followsAListThatOpensAtItsEnd(browser, origin) {
  const opened = await openList(browser, origin, '/message');
  const { page, middle, edge, position, thumb } = opened;
  await page.mouse.move(edge, middle);
  await page.locator(bar).waitFor();
  const end = await position();
  const newest = (await thumb()).y;
  assert.ok(newest > middle, 'the newest note is at the bottom');
  const { drag } = await takeThumb(opened);
  await drag(-100);
  assert.ok((await position()) < end, 'a drag up shows older notes');
  await settlesAt(thumb, newest - 100, 'the thumb follows the pointer', whileHeightsAreEstimated);
}

async function leavesPhonesAlone(browser, origin) {
  const phone = { viewport: { width: 390, height: 700 }, isMobile: true, hasTouch: true };
  const { page } = await openList(browser, origin, '/notifications', phone);
  const hides = await page
    .locator(list)
    .evaluate((node) => getComputedStyle(node, '::-webkit-scrollbar').width === '0px');
  assert.equal(hides, false, 'a phone keeps the scrollbar of its system');
}

async function appearsAtOnceWhenCalm(browser, origin) {
  const { page, middle, edge } = await openList(browser, origin, '/notifications', {
    reducedMotion: 'reduce',
  });
  await page.mouse.move(edge, middle);
  await page.locator(bar).waitFor();
  const { animationName, transitionProperty, transitionDuration } = await page
    .locator(bar)
    .evaluate((track) => ({ ...getComputedStyle(track) }));
  assert.equal(animationName, 'none', 'no fade with reduced motion');
  assert.ok(transitionProperty === 'none' || transitionDuration === '0s');
}

export async function checkScrollbar(browser, origin) {
  await followsThePointer(browser, origin);
  await followsAListThatOpensAtItsEnd(browser, origin);
  await appearsAtOnceWhenCalm(browser, origin);
  await leavesPhonesAlone(browser, origin);
}
