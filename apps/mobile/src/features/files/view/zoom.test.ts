import { largestScale, movedBy, zoomedTo, type Place, type Point } from './zoom';

const frame = { width: 400, height: 800 };
const whole = { scale: 1, x: 0, y: 0 };

const shownAt = ({ scale, x, y }: Place, { x: left, y: top }: Point) => ({
  x: frame.width / 2 + x + scale * (left - frame.width / 2),
  y: frame.height / 2 + y + scale * (top - frame.height / 2),
});

test('what is between the fingers stays there', () => {
  const held = { x: 100, y: 300 };
  const once = zoomedTo(whole, { held, now: held, scale: 2 }, frame);
  expect(shownAt(once, held)).toEqual(held);
  const now = { x: 130, y: 260 };
  const twice = zoomedTo(once, { held, now, scale: 3 }, frame);
  expect(shownAt(twice, held).x).toBeCloseTo(now.x);
  expect(shownAt(twice, held).y).toBeCloseTo(now.y);
});

test('the picture never leaves the window, and never gets smaller than it', () => {
  const corner = { x: 0, y: 0 };
  const small = zoomedTo(whole, { held: corner, now: { x: 300, y: 300 }, scale: 0.2 }, frame);
  expect(small.scale).toBe(1);
  expect(shownAt(small, corner)).toEqual(corner);
  const large = zoomedTo(whole, { held: corner, now: corner, scale: 50 }, frame);
  expect(large.scale).toBe(largestScale);
  const moved = movedBy(large, { x: 9_000, y: -9_000 }, frame);
  expect(shownAt(moved, corner).x).toBe(0);
  expect(shownAt(moved, { x: 400, y: 800 }).y).toBe(800);
});
