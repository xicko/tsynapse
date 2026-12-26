import {
  addressOf,
  divided,
  drawn,
  fits,
  idsIn,
  layoutFrom,
  limitsOf,
  mostShown,
  moved,
  neighbourOf,
  replaced,
  without,
  type Layout,
} from './layout';

const three = divided(divided('a', 'a', { direction: 'right', added: 'b' }), 'b', {
  direction: 'down',
  added: 'c',
});
const least = { width: 300, height: 200 };

test('a terminal is divided where it stands, and the areas fill the page', () => {
  expect(idsIn(three)).toEqual(['a', 'b', 'c']);
  expect(Object.fromEntries(drawn(three).areas)).toEqual({
    a: { left: 0, top: 0, width: 50, height: 100 },
    b: { left: 50, top: 0, width: 50, height: 50 },
    c: { left: 50, top: 50, width: 50, height: 50 },
  });
  expect(drawn(three).lines.map(({ path, direction }) => [path, direction])).toEqual([
    ['', 'right'],
    ['1', 'down'],
  ]);
});

test('the one beside a closed one takes its room', () => {
  expect(without(three, (id) => id === 'b')).toEqual(
    divided('a', 'a', { direction: 'right', added: 'c' }),
  );
  expect(without(three, (id) => id !== 'c')).toBe('c');
  expect(without(three, () => true)).toBeUndefined();
  expect(idsIn(replaced(three, 'a', 'd'))).toEqual(['d', 'b', 'c']);
});

test('a line moves only between what lies at its sides, and leaves room for all of it', () => {
  const room = { width: 1000, height: 800 };
  const narrow = moved(three, '1', 30);
  expect(drawn(narrow).areas.get('b')?.height).toBe(30);
  expect(drawn(narrow).areas.get('a')).toEqual(drawn(three).areas.get('a'));
  const [across, below] = drawn(three).lines;
  if (!across || !below) throw new Error('there are no lines');
  expect(limitsOf(across, room, least)).toEqual({ length: 1000, least: 300, most: 700 });
  expect(limitsOf(below, room, least)).toEqual({ length: 800, least: 200, most: 600 });
});

test.each([
  [{ width: 600, height: 400 }, true],
  [{ width: 599, height: 400 }, false],
  [{ width: 600, height: 399 }, false],
])('three terminals fit into %o: %s', (room, expected) => {
  expect(fits(three, room, least)).toBe(expected);
});

test('an uneven line needs more room', () => {
  expect(fits(moved(three, '', 25), { width: 1100, height: 400 }, least)).toBe(false);
  expect(fits(moved(three, '', 25), { width: 1200, height: 400 }, least)).toBe(true);
});

test.each([
  ['a', 'right', 'b'],
  ['b', 'left', 'a'],
  ['b', 'down', 'c'],
  ['c', 'up', 'b'],
  ['c', 'left', 'a'],
  ['a', 'left', undefined],
  ['a', 'down', undefined],
] as const)('from %s one goes %s to %s', (from, arrow, to) => {
  expect(neighbourOf(three, from, arrow)).toBe(to);
});

test('the address gives back the same layout', () => {
  const layout = moved(three, '', 35);
  expect(addressOf(layout)).toBe('r35(a,d50(b,c))');
  expect(layoutFrom(addressOf(layout))).toEqual(layout);
  const real: Layout = '0198c1a2-0000-7000-8000-000000000009';
  expect(layoutFrom(real)).toBe(real);
});

test.each([
  undefined,
  '',
  'r50(a,b',
  'r50(a)',
  'r0(a,b)',
  'r50(a,b)c',
  'r50(a,a)',
  'x50(a,b)',
  'r50(a,r50(b,r50(c,r50(d,e))))',
])('an address that nobody wrote is no layout: %s', (address) => {
  expect(layoutFrom(address)).toBeUndefined();
  expect(mostShown).toBe(4);
});
