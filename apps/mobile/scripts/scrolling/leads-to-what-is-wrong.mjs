import assert from 'node:assert/strict';

import { placesAtRest } from './keeps-its-field.mjs';

const widths = [360, 1280];
const height = 480;

async function checkSheet(browser, origin, width) {
  const page = await browser.newPage({ viewport: { width, height } });
  await page.goto(`${origin}/crons`);
  await page.getByRole('button', { name: 'New job' }).first().click();
  const send = page.getByRole('button', { name: 'Create job' });
  const title = page.getByRole('heading', { name: 'New job' });
  const lastField = page.getByRole('button', { name: /^Time zone/ });
  const message = page.getByText('Enter a name.');
  for (const press of ['first', 'second']) {
    await lastField.scrollIntoViewIfNeeded();
    await send.click();
    await message.waitFor();
    const places = await placesAtRest(page, [title, message, send]);
    const [[, start], [top, bottom], [end]] = places;
    assert.ok(
      top >= start && bottom <= end,
      `the ${press} press at ${width} px leaves the message of the name at ${top} to ${bottom}, and one sees ${start} to ${end}`,
    );
    const focused = await page.evaluate(() => document.activeElement?.getAttribute('aria-label'));
    assert.equal(focused, 'Name', `the ${press} press at ${width} px gives the focus elsewhere`);
  }
  await page.close();
}

export async function checkWrongField(browser, origin) {
  for (const width of widths) await checkSheet(browser, origin, width);
}
