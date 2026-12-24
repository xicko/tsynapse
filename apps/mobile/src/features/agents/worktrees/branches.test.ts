import type { AgentBranch } from '@tsynapse/api';

import { findBranches, firstBranch, hasMoreBranches } from './branches';

const branch = (name: string, current = false): AgentBranch => ({
  name,
  current,
  changedAt: '2026-01-02T03:04:05Z',
});

const branches = [
  branch('feat/cart'),
  branch('origin/feat/cart'),
  branch('main', true),
  branch('fix/login'),
  branch('fix/cart-total'),
  branch('old'),
];

test('a worktree begins from the branch of the folder, or from the last changed one', () => {
  expect(firstBranch(branches)).toBe('main');
  expect(firstBranch([branch('detached'), branch('other')])).toBe('detached');
  expect(firstBranch([])).toBeUndefined();
});

test('the chosen branch stays first and the others are found by their words', () => {
  expect(findBranches(branches, '', 'old')).toEqual([
    'old',
    'main',
    'feat/cart',
    'origin/feat/cart',
    'fix/login',
  ]);
  expect(findBranches(branches, 'CART fix', 'main')).toEqual(['main', 'fix/cart-total']);
  expect(findBranches(branches, 'nothing', 'gone')).toEqual(['gone']);
  expect(hasMoreBranches(branches)).toBe(true);
  expect(hasMoreBranches(branches.slice(1))).toBe(false);
});
