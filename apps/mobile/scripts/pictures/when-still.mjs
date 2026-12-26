import { Buffer } from 'node:buffer';

const pause = 700;

export async function whenStill(page, patience) {
  let before = Buffer.alloc(0);
  for (const end = Date.now() + patience; ;) {
    const picture = await page.screenshot({ type: 'png' });
    const isStill = picture.equals(before);
    if (isStill || Date.now() > end) return { picture, isStill };
    before = picture;
    await page.waitForTimeout(pause);
  }
}
