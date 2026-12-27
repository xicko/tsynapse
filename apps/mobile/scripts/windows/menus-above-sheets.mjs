import assert from 'node:assert/strict';

import { busyComputer } from '../all-pages/waits.mjs';
import { meetsTheHub } from '../scrolling/meets-the-hub.mjs';

const widths = [360, 1440];
const sheets = '[aria-modal="true"]';

async function choosesFromTheMenu(page, label) {
  const field = page.getByRole('button', { name: /^A menu, / }).last();
  await field.click();
  await page.getByRole('menuitemradio', { name: label }).click();
  await page.getByRole('button', { name: `A menu, ${label}` }).waitFor();
  await field.click();
  await page.getByRole('menu').waitFor();
  await page.keyboard.press('Escape');
  await page.getByRole('menu').waitFor({ state: 'detached' });
}

export async function checkMenus(browser, origin) {
  for (const width of widths) {
    const page = await browser.newPage({ viewport: { width, height: 800 } });
    page.setDefaultTimeout(busyComputer);
    await meetsTheHub(page);
    await page.goto(`${origin}/settings/components/sheets`);
    await page.getByRole('button', { name: 'Open a sheet' }).click();
    await choosesFromTheMenu(page, 'Open the page');
    await page.getByRole('button', { name: 'Open a sheet above it' }).click();
    await page.locator(sheets).nth(1).waitFor();
    await choosesFromTheMenu(page, 'Not now');
    assert.equal(await page.locator(sheets).count(), 2, 'Escape closed more than the menu');
    await page.close();
  }
}
