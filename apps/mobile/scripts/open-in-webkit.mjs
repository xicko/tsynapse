import { execFileSync } from 'node:child_process';

import { webkit } from 'playwright-core';

const viewport = { width: 1440, height: 900 };
const untilQuiet = 4_000;
const megabytes = { B: 1 / 1024 ** 2, KB: 1 / 1024, MB: 1, GB: 1024 };

function processes(kind) {
  return execFileSync('ps', ['-axo', 'pid=,command='], { encoding: 'utf8', maxBuffer: 2 ** 26 })
    .split('\n')
    .filter((line) => line.includes('ms-playwright') && line.includes(`com.apple.WebKit.${kind}`))
    .map((line) => Number.parseInt(line, 10));
}

function footprint(pid) {
  const text = execFileSync('footprint', ['-p', String(pid)], { encoding: 'utf8' });
  const sizeAfter = (name) => {
    const [, size, unit] = text.match(new RegExp(`${name}: ([\\d.]+) ([KMG]?B)`)) ?? [];
    return Math.round(Number(size) * megabytes[unit]);
  };
  return { now: sizeAfter('phys_footprint'), peak: sizeAfter('phys_footprint_peak') };
}

function countElements() {
  const all = document.getElementsByTagName('*');
  window.mostElements = 0;
  const count = () => {
    window.mostElements = Math.max(window.mostElements, all.length);
    requestAnimationFrame(count);
  };
  count();
}

export async function openInWebKit(origin, path = '/devices') {
  const others = new Set([...processes('WebContent'), ...processes('GPU')]);
  const browser = await webkit.launch({ headless: true });
  const context = await browser.newContext({ viewport, deviceScaleFactor: 2 });
  const page = await context.newPage();
  await page.addInitScript(countElements);
  await page.goto(`${origin}${path}`);
  await page.waitForTimeout(2_500);
  const [pageProcess] = processes('WebContent').filter((pid) => !others.has(pid));
  const [drawing] = processes('GPU').filter((pid) => !others.has(pid));

  const size = async () => {
    await page.waitForTimeout(untilQuiet);
    const elements = await page.evaluate(() => {
      const most = window.mostElements;
      window.mostElements = 0;
      return most;
    });
    return { ...footprint(pageProcess), graphics: footprint(drawing).now, elements };
  };

  return {
    page,
    size,
    sizeAtLast: async () => {
      await page.requestGC();
      return size();
    },
    showTab: async (name) => {
      await page
        .getByRole('link', { name: new RegExp(`^${name}`) })
        .first()
        .click();
      await page.waitForTimeout(700);
    },
    close: () => browser.close(),
  };
}
