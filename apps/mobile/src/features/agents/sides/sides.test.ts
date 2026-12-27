import {
  addressOf,
  besideSession,
  chosen,
  opened,
  placeOf,
  put,
  rewritten,
  sidesIn,
  without,
  type Sides,
} from './sides';

const alone: Sides = { active: { show: 'a', changes: 'a' } };
const both: Sides = {
  active: { show: 'b' },
  other: { place: 'left', address: { show: 'a', changes: 'a' } },
};
const swapped: Sides = {
  active: { show: 'a', changes: 'a' },
  other: { place: 'right', address: { show: 'b' } },
};

test('the address brings both sides back with what stands beside each chat', () => {
  expect(addressOf(both)).toEqual({ show: 'b', left: 'show=a&changes=a' });
  expect(sidesIn(addressOf(both))).toEqual(both);
  expect(sidesIn(addressOf(alone))).toEqual(alone);
});

test.each([
  ['the same session twice', { show: 'a', right: 'show=a' }],
  ['a side without anything', { show: 'a', right: 'tab=load' }],
  ['a side without the one that has the keyboard', { right: 'show=b' }],
])('an address with %s has one side', (_, address) => {
  expect(sidesIn(address).other).toBeUndefined();
});

test('a session opens at the right, or in the place of the one that rests', () => {
  expect(put(alone, 'b', 'right')).toEqual(both);
  expect(put({ active: {} }, 'b', 'right')).toEqual({ active: { show: 'b' } });
  expect(put(both, 'c', 'left')).toEqual({
    active: { show: 'c' },
    other: { place: 'right', address: { show: 'b' } },
  });
  expect(put(both, 'c', 'right')).toEqual({
    active: { show: 'c' },
    other: { place: 'left', address: { show: 'a', changes: 'a' } },
  });
});

test('one that is there already gets the keyboard, and changes its side only when asked', () => {
  expect(put(both, 'a', 'left')).toEqual(swapped);
  expect(put(alone, 'a', 'right')).toEqual(alone);
  expect(put(both, 'a', 'right')).toEqual({
    active: { show: 'a', changes: 'a' },
    other: { place: 'left', address: { show: 'b' } },
  });
});

test('the keyboard goes to the other side and comes back with nothing lost', () => {
  expect(chosen(both, 'left')).toEqual(swapped);
  expect(chosen(both, 'right')).toEqual(both);
  expect(chosen(chosen(both, 'left'), 'right')).toEqual(both);
});

test('the list changes the side with the keyboard, or goes to the one that shows it', () => {
  expect(opened(both, { show: 'c' })).toEqual({ ...both, active: { show: 'c' } });
  expect(opened(both, { project: 'p' })).toEqual({ ...both, active: { project: 'p' } });
  expect(opened(both, { show: 'a' })).toEqual(swapped);
  expect(opened(both, { show: 'a', at: '7' })).toEqual({
    ...swapped,
    active: { show: 'a', at: '7' },
  });
  expect(opened(alone, { show: 'a' })).toEqual({ active: { show: 'a' } });
});

test('a side that closes leaves the other one', () => {
  expect(placeOf(both, 'b')).toBe('right');
  expect(without(both, 'right')).toEqual(alone);
  expect(without(both, 'left')).toEqual({ active: { show: 'b' } });
  expect(without(alone, 'left')).toEqual({ active: {} });
});

test('what comes late for the other side opens there and leaves the keyboard alone', () => {
  expect(besideSession(both, 'a', { terminal: 't' })).toEqual({
    ...both,
    other: { place: 'left', address: { show: 'a', terminal: 't' } },
  });
  expect(besideSession(both, 'b', { page: 'p' })).toEqual({
    ...both,
    active: { show: 'b', page: 'p' },
  });
});

test('a side writes only into its own part of the address, and not when it shows another one', () => {
  const artifacts = { view: 'artifacts' };
  expect(rewritten(both, { show: 'a' }, artifacts)).toEqual({
    ...both,
    other: { place: 'left', address: { show: 'a', changes: 'a', view: 'artifacts' } },
  });
  expect(rewritten(both, { show: 'b' }, artifacts).active).toEqual({
    show: 'b',
    view: 'artifacts',
  });
  expect(rewritten(both, { show: 'c' }, artifacts)).toEqual(both);
});
