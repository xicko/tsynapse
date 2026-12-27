import { QueryClient, QueryObserver } from '@tanstack/react-query';

import { createTurns } from '@/queries/turns';
import { untilQuiet } from '@/testing/turns';

import { createQueryRefresher } from './query-refresher';

type Answer = (value: string) => void;

const queryKey = ['nodes', 'list'];

function watchQuery() {
  const answers: Answer[] = [];
  const queryClient = new QueryClient();
  const observer = new QueryObserver(queryClient, {
    queryKey,
    queryFn: () => new Promise<string>((resolve) => answers.push(resolve)),
    retry: false,
  });
  const stop = observer.subscribe(() => undefined);
  const answer = async (index: number, value: string) => {
    answers[index]?.(value);
    await untilQuiet();
  };
  return {
    answers,
    answer,
    queryClient,
    refresher: createQueryRefresher(queryClient, createTurns()),
    stop,
  };
}

test('a burst of events costs one more fetch, and the last one is never lost', async () => {
  const { answers, answer, queryClient, refresher, stop } = watchQuery();
  await answer(0, 'first');
  refresher.refresh([queryKey]);
  await untilQuiet();
  for (let event = 0; event < 50; event += 1) refresher.refresh([queryKey]);
  await untilQuiet();
  expect(answers).toHaveLength(2);
  await answer(1, 'before the burst ended');
  expect(answers).toHaveLength(3);
  await answer(2, 'last');
  expect(answers).toHaveLength(3);
  expect(queryClient.getQueryData(queryKey)).toBe('last');
  stop();
  queryClient.clear();
});

test('news about what no page ever asked for costs one look', () => {
  const { queryClient, stop } = watchQuery();
  const turns = { take: jest.fn(), end: jest.fn() };
  const { refresh } = createQueryRefresher(queryClient, turns);
  refresh([['sessions', 'another'], ['nodes']]);
  expect(turns.take.mock.calls.map(([name]: [string]) => name)).toEqual(['["nodes"]']);
  stop();
  queryClient.clear();
});

test('a slow query does not hold back another', async () => {
  const { answer, queryClient, refresher, stop } = watchQuery();
  await answer(0, 'first');
  const other = jest.fn(() => Promise.resolve('other'));
  const observer = new QueryObserver(queryClient, { queryKey: ['settings'], queryFn: other });
  const stopOther = observer.subscribe(() => undefined);
  await untilQuiet();
  refresher.refresh([queryKey]);
  refresher.refresh([['settings']]);
  await untilQuiet();
  expect(other).toHaveBeenCalledTimes(2);
  stop();
  stopOther();
  queryClient.clear();
});
