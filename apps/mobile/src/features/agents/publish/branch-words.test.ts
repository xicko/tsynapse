import type { AgentPullRequest, AgentSessionBranch } from '@tsynapse/api';

import { branchText, pullRequestProblem, pullRequestText } from './branch-words';

const branch: AgentSessionBranch = { name: 'fix', main: 'main', uncommitted: 0, unpushed: 0 };

const pullRequest: AgentPullRequest = {
  number: 12,
  title: 'Fix the cart',
  url: 'https://github.com/someone/shop/pull/12',
  state: 'open',
  draft: false,
  conflicts: false,
  base: 'main',
  checks: { passed: 0, failed: 0, running: 0 },
};

test.each<[string, Partial<AgentSessionBranch>]>([
  ['Everything is pushed, no pull request yet', {}],
  ['Everything is pushed', { name: 'main' }],
  [
    '1 file not committed, 2 commits not pushed, no pull request yet',
    { uncommitted: 1, unpushed: 2 },
  ],
  ['Everything is pushed', { pullRequestUnknown: 'signed_out' }],
  ['Nowhere to push to', { pullRequestUnknown: 'no_remote' }],
])('a branch without a pull request: %s', (text, fields) => {
  expect(branchText({ ...branch, ...fields })).toBe(text);
});

test('a folder that is too large to compare is not called clean', () => {
  const { uncommitted: _, ...large } = branch;
  expect(branchText({ ...large, name: 'main' })).toBe('Every commit is pushed');
});

test.each<[string, string | undefined, Partial<AgentPullRequest>]>([
  ['Open', undefined, {}],
  ['Draft, 1 check runs', undefined, { draft: true, checks: { passed: 0, failed: 0, running: 1 } }],
  [
    'Open, approved, 2 of 6 checks still run',
    undefined,
    { review: 'approved', checks: { passed: 4, failed: 0, running: 2 } },
  ],
  [
    'Open, changes wanted',
    '1 of 6 checks failed, conflicts with main',
    { review: 'changes_wanted', conflicts: true, checks: { passed: 3, failed: 1, running: 2 } },
  ],
  ['Merged', undefined, { state: 'merged', checks: { passed: 3, failed: 1, running: 0 } }],
])('a pull request: %s, %s', (text, problem, fields) => {
  const shown = { ...pullRequest, ...fields };
  expect(pullRequestText(shown, branch)).toBe(text);
  expect(pullRequestProblem(shown)).toBe(problem);
});

test('a pull request tells what is not in it yet', () => {
  expect(pullRequestText(pullRequest, { ...branch, uncommitted: 2, unpushed: 1 })).toBe(
    'Open, 2 files not committed, 1 commit not pushed',
  );
});
