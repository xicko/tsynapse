import { t } from '@lingui/core/macro';
import type { AgentBranch, AgentBranchList } from '@tsynapse/api';

const shown = 5;

type Obstacle = NonNullable<AgentBranchList['obstacle']>;

const reasons: Readonly<Record<Obstacle, string>> = {
  no_git: t`Git is not installed on this computer.`,
  no_repository: t`the folder has no Git repository.`,
  slow: t`Git took too long there.`,
  above: t`its Git repository begins above the folders where agents may work.`,
  no_commit: t`its Git repository has no commit yet.`,
  unreadable: t`Git could not read its repository.`,
};

export function whyNoWorktree(obstacle: Obstacle): string {
  return t`No worktree of its own here: ${reasons[obstacle]}`;
}

export function firstBranch(branches: readonly AgentBranch[]): string | undefined {
  return (branches.find(({ current }) => current) ?? branches[0])?.name;
}

export function hasMoreBranches(branches: readonly AgentBranch[]): boolean {
  return branches.length > shown;
}

export function findBranches(
  branches: readonly AgentBranch[],
  typed: string,
  chosen: string,
): readonly string[] {
  const words = typed.toLowerCase().split(/\s+/).filter(Boolean);
  const current = branches.filter((branch) => branch.current);
  const others = branches.filter((branch) => !branch.current);
  const found = [...current, ...others]
    .map(({ name }) => name)
    .filter((name) => name !== chosen)
    .filter((name) => words.every((word) => name.toLowerCase().includes(word)));
  return [chosen, ...found.slice(0, shown - 1)];
}
