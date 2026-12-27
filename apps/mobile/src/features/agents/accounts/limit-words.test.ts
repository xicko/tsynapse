import type * as Words from './limit-words';

const told = ['5 hours', '7 days', '7 days, Opus', '30 days'];

test('the name of a limit stays as the computer told it in English', () => {
  const { limitName } = jest.requireActual<typeof Words>('./limit-words');
  expect(told.map(limitName)).toEqual(told);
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
  expect(words?.limitName('7 days, Opus')).toBe('7 өдөр, Opus');
  expect(words?.lacksShortLimit({ limits: [{ name: '5 hours', used: 1 }] })).toBe(false);
});
