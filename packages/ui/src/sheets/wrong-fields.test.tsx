import { renderHook } from '@testing-library/react-native';
import { useReducedMotion } from 'react-native-reanimated';

import { useWrongFields } from './wrong-fields';

jest.mock('react-native-reanimated', () => {
  const actual = jest.requireActual<object>('react-native-reanimated');
  const calm = { value: jest.fn(() => false), enumerable: true };
  return Object.create(actual, { useReducedMotion: calm }) as object;
});

const at = (top: number, height: number) => ({
  getBoundingClientRect: () => ({ left: 0, top, width: 300, height }),
});

const scrollTo = jest.fn();
const focusFieldOf = jest.fn();
const topOfSheet = 100;
const scrolledBy = 400;
const scroller = { topOfContent: () => topOfSheet - scrolledBy, scrollTo, focusFieldOf };
const view = { current: at(topOfSheet, 520) };
const buttons = { current: at(520, 100) };

function fieldsAt(...tops: readonly number[]) {
  const { result } = renderHook(() => useWrongFields({ view, buttons, scroller }));
  const notes = tops.map((top) => ({ current: at(top, 20) }));
  const removals = notes.map((note) => result.current.add(note));
  return { notes, removals, showFirst: () => result.current.showFirst() };
}

beforeEach(() => {
  jest.clearAllMocks();
  jest.mocked(useReducedMotion).mockReturnValue(false);
  jest.useFakeTimers();
});
afterEach(() => jest.useRealTimers());

test('the topmost wrong field comes to the middle of what one sees above the buttons', () => {
  const { notes, showFirst } = fieldsAt(900, -100, 300);
  showFirst();
  expect(scrollTo.mock.calls).toEqual([[view.current, 0, true]]);
  expect(focusFieldOf).toHaveBeenCalledWith(notes[1]?.current, view.current);
});

test('a field below is scrolled to from where the sheet stands', () => {
  fieldsAt(900).showFirst();
  expect(scrollTo).toHaveBeenCalledWith(view.current, 1000, true);
});

test.each([
  ['in view', 300, 0],
  ['behind the buttons', 510, 1],
])('a field %s', (_, top, times) => {
  fieldsAt(top).showFirst();
  expect(scrollTo).toHaveBeenCalledTimes(times);
  expect(focusFieldOf).toHaveBeenCalledTimes(1);
});

test('a message that pushed itself out of view while it unfolded is brought back', () => {
  const { notes, showFirst } = fieldsAt(490);
  showFirst();
  expect(scrollTo).not.toHaveBeenCalled();
  const [note] = notes;
  if (note) note.current = at(515, 20);
  jest.runAllTimers();
  expect(scrollTo).toHaveBeenCalledTimes(1);
  expect(focusFieldOf).toHaveBeenCalledTimes(1);
});

test('it jumps there with less motion, and stays when nothing is wrong any more', () => {
  jest.mocked(useReducedMotion).mockReturnValue(true);
  const { removals, showFirst } = fieldsAt(900);
  showFirst();
  expect(scrollTo).toHaveBeenCalledWith(view.current, 1000, false);
  for (const remove of removals) remove();
  scrollTo.mockClear();
  showFirst();
  expect(scrollTo).not.toHaveBeenCalled();
});
