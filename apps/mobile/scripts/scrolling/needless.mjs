import { sessionId } from '../../src/testing/example-hub.ts';
import { busyComputer, settles } from '../all-pages/waits.mjs';

const height = 700;
const fades = 400;
const widths = [360, 768, 1440];
const pages = [
  { path: '/devices', shows: 'laptop', opens: ['More for phone', 'Search'] },
  { path: '/devices/phone', shows: 'phone', opens: [] },
  { path: '/devices/phone?tab=settings', shows: 'Rename', opens: ['Rename'] },
  { path: '/notifications', shows: 'Message 0', opens: ['Filter'] },
  { path: '/message', shows: 'Some words', pointed: true, opens: ['Delete message'] },
  { path: '/agents', shows: 'shop', opens: [] },
  {
    path: `/agents/${sessionId}`,
    shows: 'What it does',
    opens: ['Show the details'],
    opened: 'Changed',
  },
  { path: '/crons', shows: 'Stand up', opens: ['New job'] },
  { path: '/settings', shows: 'What rings, and how loud', opens: [] },
  { path: '/settings/this-device', shows: 'Theme', opens: [] },
  { path: '/hub', shows: 'Backups', opens: ['Connect another device'] },
];
const onlyBesidePages = 'Search';

function findNeedlessScrolling() {
  const scrolls = (overflow) => overflow === 'auto' || overflow === 'scroll';
  const nameOf = (element) => {
    const known = element.closest('[data-testid], [role], [aria-label]');
    const { testid } = known?.dataset ?? {};
    return testid ?? known?.getAttribute('aria-label') ?? known?.getAttribute('role') ?? 'page';
  };
  const found = [];
  const page = document.documentElement;
  if (page.scrollWidth > page.clientWidth) {
    found.push(`the page is ${page.scrollWidth - page.clientWidth} px wider than the window`);
  }
  for (const element of document.querySelectorAll('body *')) {
    const { overflowX, overflowY, borderLeftWidth, borderRightWidth } = getComputedStyle(element);
    if (!scrolls(overflowX) && !scrolls(overflowY)) continue;
    const name = `"${nameOf(element)}"`;
    const hidden = element.scrollWidth - element.clientWidth;
    if (scrolls(overflowY) && hidden > 0) found.push(`${name} is ${hidden} px too wide`);
    const borders = parseFloat(borderLeftWidth) + parseFloat(borderRightWidth);
    const taken = element.offsetWidth - element.clientWidth - Math.round(borders);
    if (taken > 0) found.push(`the scrollbar of ${name} takes ${taken} px`);
  }
  return found;
}

async function lookAtPage(page, origin, { path, shows, pointed, opens, opened }, width) {
  const found = [];
  const load = async () => {
    await page.goto(`${origin}${path}`);
    const shown = page.getByText(shows).filter({ visible: true });
    await shown.first().waitFor();
    if (pointed) await shown.last().hover();
  };
  const look = async (where) => {
    for (const problem of await page.evaluate(findNeedlessScrolling)) {
      found.push(`${where} at ${width} px: ${problem}`);
    }
  };
  await load();
  await look(path);
  for (const label of opens) {
    const buttons = page.getByRole('button', { name: label }).filter({ visible: true });
    const button = pointed ? buttons.last() : buttons.first();
    if (label === onlyBesidePages && (await button.count()) === 0) continue;
    await button.click();
    if (opened) await page.getByText(opened).filter({ visible: true }).first().waitFor();
    await settles(page, fades);
    await look(`"${label}" on ${path}`);
    await load();
  }
  return found;
}

export async function needlessScrolling(browser, origin) {
  const found = await Promise.all(
    widths.map(async (width) => {
      const page = await browser.newPage({ viewport: { width, height } });
      page.setDefaultTimeout(busyComputer);
      const ofPages = [];
      for (const wanted of pages) ofPages.push(...(await lookAtPage(page, origin, wanted, width)));
      return ofPages;
    }),
  );
  return [...new Set(found.flat())];
}
