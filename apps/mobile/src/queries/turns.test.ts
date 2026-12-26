import { createTurns } from './turns';

const rest = 2_000;

beforeEach(() => jest.useFakeTimers());
afterEach(() => jest.useRealTimers());

test('the first one runs at once, and what comes in its rest becomes one more', async () => {
  const work = jest.fn(() => Promise.resolve());
  const turns = createTurns();
  turns.take('list', { work, rest });
  await jest.advanceTimersByTimeAsync(0);
  expect(work).toHaveBeenCalledTimes(1);
  for (let event = 0; event < 20; event += 1) turns.take('list', { work, rest });
  await jest.advanceTimersByTimeAsync(rest - 1);
  expect(work).toHaveBeenCalledTimes(1);
  await jest.advanceTimersByTimeAsync(10 * rest);
  expect(work).toHaveBeenCalledTimes(2);
});

test('one that rests does not hold back another', async () => {
  const work = jest.fn(() => Promise.resolve());
  const turns = createTurns();
  turns.take('list', { work, rest });
  turns.take('other', { work, rest });
  await jest.advanceTimersByTimeAsync(0);
  expect(work).toHaveBeenCalledTimes(2);
});

test('after the end nothing runs any more, and a new beginning starts at once', async () => {
  const work = jest.fn(() => Promise.resolve());
  const turns = createTurns();
  turns.take('list', { work, rest });
  await jest.advanceTimersByTimeAsync(0);
  turns.take('list', { work, rest });
  turns.end();
  await jest.advanceTimersByTimeAsync(10 * rest);
  expect(work).toHaveBeenCalledTimes(1);
  turns.take('list', { work, rest });
  await jest.advanceTimersByTimeAsync(0);
  expect(work).toHaveBeenCalledTimes(2);
});
