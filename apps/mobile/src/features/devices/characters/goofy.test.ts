import { characters, rowsOf } from './characters';
import { poseOf } from './goofy';
import { beatsOfARound, beatsOfMovement, poses } from './poses';
import { beat, cellAt, columns, rows } from './sprite-sheet';

const goofyOnes = characters.flatMap((character, place) =>
  character.goofy ? [{ ...character, goofy: character.goofy, place }] : [],
);
const usual = poses.online.cells;
const calm = 0;

function changesIn(cells: readonly number[]): number[] {
  return cells.flatMap((cell, now) => (cell === cellAt(cells, now - 1) ? [] : [now]));
}

function startsOfMoves(cells: readonly number[]): number[] {
  const ofItsOwn = cells.flatMap((cell, now) => (cell >= columns * rows ? [now] : []));
  const apart = 10 * beatsOfARound;
  return ofItsOwn.filter((now, index) => now - (ofItsOwn[index - 1] ?? -Infinity) > apart);
}

describe.each(goofyOnes)('$name', (character) => {
  const { goofy, place } = character;
  const standing = [
    ['in a list', poseOf(goofy, 'online', { plays: 'far' })],
    ['on its page', poseOf(goofy, 'online', { plays: 'close' })],
  ] as const;

  test.each(standing)('moves %s only while all others move', (_, { cells, phaseOf }) => {
    const places = changesIn(cells).map((now) => (now - phaseOf(place)) % beatsOfARound);
    const inARound = places.map((now) => (now + beatsOfARound) % beatsOfARound);
    expect(cells.length % beatsOfARound).toBe(0);
    expect(Math.min(...inARound)).toBeGreaterThanOrEqual(1);
    expect(Math.max(...inARound)).toBeLessThanOrEqual(beatsOfMovement);
  });

  test.each(standing)('wakes the app %s no more often than another', (_, { cells }) => {
    const wakesOf = (all: readonly number[]) => changesIn(all).length / all.length;
    expect(wakesOf(cells)).toBeLessThanOrEqual(wakesOf(usual));
  });

  test.each(standing)('does something %s once in 3 to 5 minutes', (_, { cells }) => {
    const starts = startsOfMoves(cells);
    const waits = starts.map((now, index) => {
      const next = starts[index + 1] ?? (starts[0] ?? 0) + cells.length;
      return ((next - now) * beat) / 60_000;
    });
    expect(waits.length).toBeGreaterThanOrEqual(3);
    expect(Math.min(...waits)).toBeGreaterThanOrEqual(3);
    expect(Math.max(...waits)).toBeLessThanOrEqual(5);
  });

  test('comes close only on the page of its device', () => {
    const [inAList, onItsPage] = standing.map(([, { cells }]) => new Set(cells));
    const only = [...(onItsPage ?? [])].filter((cell) => !inAList?.has(cell));
    expect(only.sort()).toEqual([28, 29, 30, 31]);
  });

  test('asks for no cell that its picture lacks', () => {
    const all = [...goofy.asleep, goofy.online, goofy.onlineAndClose];
    expect(Math.max(...all.flatMap(({ cells }) => cells))).toBeLessThan(
      columns * rowsOf(character),
    );
  });

  test('sleeps in one pose until its device is back, and in another the next time', () => {
    const poseAt = (asleepSince?: string) =>
      poseOf(goofy, 'offline', { asleepSince, plays: 'nothing' });
    expect(poseAt('2026-12-27T10:00:03.1Z')).toBe(poseAt('2026-12-27T10:00:03.1Z'));
    const nights = [0, 1, 2, 3, 4].map((second) => poseAt(`2026-12-27T10:00:0${second}Z`));
    expect(new Set(nights.flatMap(({ cells }) => cells)).size).toBe(5);
    expect(nights.every(({ cells }) => cells.length === 1)).toBe(true);
    expect(poseAt()).toBe(poses.offline);
  });

  test('is as calm as all others where it is small', () => {
    expect(poseOf(goofy, 'online', { plays: 'nothing' })).toBe(poses.online);
  });

  test('is in use, works, hops and wakes up like all others', () => {
    for (const state of ['inUse', 'working', 'glad', 'waking'] as const) {
      expect(poseOf(goofy, state, { plays: 'close' })).toBe(poses[state]);
    }
  });

  test('stands still in the picture that is shown without movement', () => {
    expect(standing.map(([, { cells }]) => cells[0])).toEqual([calm, calm]);
  });
});
