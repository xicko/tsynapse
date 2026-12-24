import type { LineComment } from './comment-store';
import { withComments } from './comment-text';

const comments: readonly LineComment[] = [
  { path: 'src/a.ts', side: 'new', line: 12, content: '  const a = 1;', note: 'Name it.\n' },
  { path: 'src/b.ts', side: 'old', line: 3, content: 'x'.repeat(400), note: 'Why?' },
];

test('comments follow the text with their file, line and content', () => {
  expect(withComments('Two things.', comments)).toBe(
    [
      'Two things.',
      'Comments on the changes:',
      'src/a.ts, line 12:\n>   const a = 1;\nName it.',
      `src/b.ts, line 3, removed:\n> ${'x'.repeat(300)}…\nWhy?`,
    ].join('\n\n'),
  );
});

test('a message without comments or without text stays plain', () => {
  expect(withComments(' as it is ', [])).toBe(' as it is ');
  expect(withComments('  ', comments.slice(0, 1))).toBe(
    'Comments on the changes:\n\nsrc/a.ts, line 12:\n>   const a = 1;\nName it.',
  );
});
