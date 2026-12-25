import { publishText, steps } from './publish-text';

const never = {
  push: /Never push to the main branch/,
  force: /Never push with force/,
  second: /open no second one/,
};

test('a commit is told not to push, and nothing about pull requests', () => {
  const text = publishText('commit', '');
  expect(text).toContain('Do not push it.');
  expect(text).not.toMatch(never.push);
  expect(text).not.toContain('Also:');
});

test.each(['push', 'pull_request'] as const)(
  '%s never touches the main branch, and never with force',
  (howFar) => {
    const text = publishText(howFar, '');
    expect(text).toMatch(never.push);
    expect(text).toMatch(never.force);
  },
);

test('only a pull request looks for the one that is open already', () => {
  const having = steps.filter(({ value }) => never.second.test(publishText(value, '')));
  expect(having.map(({ value }) => value)).toEqual(['pull_request']);
});

test.each(steps)('$title follows the repository and stops at a hook', ({ value }) => {
  const text = publishText(value, '  As a draft.\n');
  expect(text).toContain('Follow the rules of this repository');
  expect(text).toContain('Do not go around it.');
  expect(text).toMatch(/\n\nAlso:\nAs a draft\.$/);
});
