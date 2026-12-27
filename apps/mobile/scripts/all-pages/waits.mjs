export const busyComputer = 120_000;

function movesEnd() {
  const comesToAnEnd = ({ playState, effect }) =>
    playState === 'running' && effect.getComputedTiming().endTime !== Infinity;
  const moves = document.getAnimations().filter(comesToAnEnd);
  return Promise.allSettled(moves.map(({ finished }) => finished)).then(() => undefined);
}

export async function settles(page, pause) {
  await page.waitForTimeout(pause);
  await page.evaluate(movesEnd);
}
