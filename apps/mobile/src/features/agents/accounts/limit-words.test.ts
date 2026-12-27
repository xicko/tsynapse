import type * as Words from './limit-words';

const told = ['5 hours', '7 days', '7 days, Opus', '30 days'];

test('the name of a limit stays as the computer told it in English', () => {
  const { limitName } = jest.requireActual<typeof Words>('./limit-words');
  expect(told.map((name) => limitName({ name }))).toEqual(told);
});

test('the length of a limit counts and not its name', () => {
  const { lacksShortLimit, limitName } = jest.requireActual<typeof Words>('./limit-words');
  const limit = { name: 'a session', used: 1, windowMinutes: 300 };
  expect(limitName(limit)).toBe('5 hours');
  expect(lacksShortLimit({ limits: [limit] })).toBe(false);
  expect(lacksShortLimit({ limits: [{ ...limit, windowMinutes: 10_080 }] })).toBe(true);
});

test('the span of a limit is told in Mongolian, and the model keeps its name', async () => {
  let words: typeof Words | undefined;
  await jest.isolateModulesAsync(async () => {
    const [{ speak }, { messages }] = await Promise.all([
      import('@/language/speak'),
      import('@/language/mn.po'),
    ]);
    speak('mn', messages);
    words = await import('./limit-words');
  });
  expect(words?.limitName({ name: '7 days, Opus' })).toBe('7 өдөр, Opus');
  expect(words?.lacksShortLimit({ limits: [{ name: '5 hours', used: 1 }] })).toBe(false);
  expect(words?.limitName({ name: '30 days, Opus', windowMinutes: 43_200 })).toBe('30 өдөр, Opus');
  expect(words?.limitName({ name: '24 hours', windowMinutes: 1440 })).toBe('24 цаг');
});
