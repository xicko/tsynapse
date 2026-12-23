import { act, renderHook } from '@testing-library/react-native';

import { useMovingRows } from './use-moving-rows';

type Props = { readonly keys: string; readonly listId?: string; readonly still?: boolean };

const keyOf = (row: string) => row;

function start(props: Props) {
  const hook = renderHook(
    ({ keys, ...rest }: Props) => useMovingRows({ rows: Array.from(keys), keyOf, ...rest }),
    { initialProps: props },
  );
  const drawn = () =>
    hook.result.current.rows.map(({ row, moves }) => `${row}${moves ? ` ${moves}` : ''}`);
  return { ...hook, drawn };
}

beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

test('a row that leaves is there until it has closed', () => {
  const { rerender, drawn } = start({ keys: 'abc' });
  rerender({ keys: 'ac' });
  expect(drawn()).toEqual(['a', 'b out', 'c']);
  act(() => jest.advanceTimersByTime(1_000));
  expect(drawn()).toEqual(['a', 'c']);
});

test('a row that comes opens once', () => {
  const { rerender, drawn } = start({ keys: 'ac' });
  rerender({ keys: 'abc' });
  expect(drawn()).toEqual(['a', 'b in', 'c']);
  act(() => jest.advanceTimersByTime(1_000));
  expect(drawn()).toEqual(['a', 'b here', 'c']);
});

test('another list and a list with several columns are drawn at once', () => {
  const { rerender, drawn } = start({ keys: 'abc', listId: 'one' });
  rerender({ keys: 'ac', listId: 'two' });
  expect(drawn()).toEqual(['a', 'c']);
  rerender({ keys: 'c', listId: 'two', still: true });
  expect(drawn()).toEqual(['c']);
});

test('a row that was swiped away does not close a second time', () => {
  const { rerender, result, drawn } = start({ keys: 'abc' });
  act(() => result.current.markClosed('b'));
  rerender({ keys: 'ac' });
  expect(drawn()).toEqual(['a', 'c']);
});
