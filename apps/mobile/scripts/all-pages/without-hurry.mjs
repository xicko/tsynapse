import { setTimeout as sleep } from 'node:timers/promises';

import { now } from '../../src/testing/every-answer/index.ts';

const pause = 50;
const passes = 10;
const steps = 60;
const installsWithin = 10_000;

async function letTimePassSlowly(page) {
  try {
    for (let step = 0; step < steps; step += 1) {
      await sleep(pause);
      await page.clock.runFor(passes);
    }
    await page.clock.resume();
  } catch (error) {
    if (!page.isClosed()) throw error;
  }
}

export const withoutHurry = {
  beforeOpening: async (page) => {
    await page.clock.pauseAt(new Date(now).getTime() + installsWithin);
    void letTimePassSlowly(page);
  },
};
