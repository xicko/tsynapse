import { followerOf, lengthOf, wayOf, type Movement, type Position } from './movement';

type Files = { readonly readFileSync: (file: string, encoding: 'utf8') => string };
type Example = Movement & {
  readonly name: string;
  readonly now: string;
  readonly length: number;
  readonly position: Position;
};

const { readFileSync } = jest.requireActual<Files>('node:fs');
const root = (expect.getState().testPath ?? '').replace(/apps.mobile.+$/, '');
const examples = JSON.parse(
  readFileSync(`${root}server/internal/mocklocations/testdata/movement.json`, 'utf8'),
) as readonly Example[];

test.each(examples)('$name', ({ now, length, position, name: _, ...movement }) => {
  const found = followerOf(movement)(Date.parse(now));
  expect(lengthOf(wayOf(movement.points, movement.repeat))).toBeCloseTo(length, 3);
  expect(found?.isAtEnd).toBe(position.isAtEnd);
  expect(found?.latitude).toBeCloseTo(position.latitude, 6);
  expect(found?.longitude).toBeCloseTo(position.longitude, 6);
  expect(found?.bearing).toBeCloseTo(position.bearing, 3);
  expect(found?.metersPerSecond).toBeCloseTo(position.metersPerSecond, 3);
  expect(found?.travelled).toBeCloseTo(position.travelled, 3);
});
