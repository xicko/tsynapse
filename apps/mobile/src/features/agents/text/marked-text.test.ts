import { markedParts } from './marked-text';

test('what an agent wrote is told apart from what the hub says about it', () => {
  const news = [
    'News of the workers.',
    '',
    'fix (1a2b3c) on desk ended its turn. Its last message:',
    '',
    '> # Done',
    '> ',
    '> Ask \\@someone, not me\\@here',
    '',
    'more (4d5e6f) on attic failed.',
  ].join('\n');
  expect(markedParts(news)).toEqual([
    { text: 'fix (1a2b3c) on desk ended its turn. Its last message:', isQuoted: false },
    { text: '# Done\n\nAsk @someone, not me\\@here', isQuoted: true },
    { text: 'more (4d5e6f) on attic failed.', isQuoted: false },
  ]);
});

test('a text without marks is shown whole', () => {
  expect(markedParts('one line')).toEqual([{ text: 'one line', isQuoted: false }]);
});
