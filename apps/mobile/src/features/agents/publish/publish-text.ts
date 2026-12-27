import { t } from '@lingui/core/macro';
import type { AgentSessionBranch } from '@tsynapse/api';

export type HowFar = 'commit' | 'push' | 'pull_request';

export const wishLimit = 2_000;

type Step = {
  readonly value: HowFar;
  readonly title: string;
  readonly short: string;
  readonly explanation: string;
};

export const steps: readonly Step[] = [
  {
    value: 'pull_request',
    title: t`Commit, push and open a pull request`,
    short: t`Open a pull request…`,
    explanation: t`The work is ready to be looked at. It is not merged.`,
  },
  {
    value: 'push',
    title: t`Commit and push`,
    short: t`Commit and push…`,
    explanation: t`On a branch of its own, without a pull request.`,
  },
  {
    value: 'commit',
    title: t`Commit`,
    short: t`Commit…`,
    explanation: t`Nothing leaves the computer.`,
  },
];

const intoOpenOne = t`It goes into the pull request that is open.`;

export function stepsFor(branch: AgentSessionBranch | undefined): readonly Step[] {
  if (branch?.pullRequestUnknown === 'no_remote') {
    return steps.filter(({ value }) => value === 'commit');
  }
  if (branch?.pullRequest?.state !== 'open') return steps;
  return steps
    .filter(({ value }) => value !== 'pull_request')
    .map((step) => (step.value === 'push' ? { ...step, explanation: intoOpenOne } : step));
}

const orders: Readonly<Record<HowFar, string>> = {
  commit: 'Commit your work of this session. Do not push it.',
  push: 'Commit your work of this session and push its branch. Open no new pull request.',
  pull_request: 'Commit your work of this session, push its branch and open a pull request.',
};

const always = [
  'Commit only what belongs to the task of this session.',
  'Leave every other change in the folder as it is, and name it in your answer.',
  'Follow the rules of this repository for branches, checks, commit messages and pull requests.',
  'Commit no passwords, keys or tokens, and no files that hold them, such as .env.',
];

const beforePush = [
  'Never push to the main branch of the repository. When you are on it, make a branch for this work first.',
  'Never push with force, and merge nothing.',
];

const onePullRequest =
  'When this branch has an open pull request already, push to it and open no second one.';

const whenStopped =
  'When a check, a hook or a missing login stops you, say what is missing and stop there. Do not go around it.';

const endings: Readonly<Record<HowFar, string>> = {
  commit: 'End with the name of the branch and the title of each commit.',
  push: 'End with the name of the branch and the title of each commit.',
  pull_request: 'End with the address of the pull request.',
};

export function publishText(howFar: HowFar, wish: string): string {
  const rules = [
    ...always,
    ...(howFar === 'commit' ? [] : beforePush),
    ...(howFar === 'pull_request' ? [onePullRequest] : []),
    whenStopped,
    endings[howFar],
  ];
  const listed = rules.map((rule) => `- ${rule}`).join('\n');
  const asked = wish.trim();
  return [orders[howFar], listed, ...(asked ? [`Also:\n${asked}`] : [])].join('\n\n');
}
