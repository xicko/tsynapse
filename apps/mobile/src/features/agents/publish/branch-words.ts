import { plural, t } from '@lingui/core/macro';
import type { AgentPullRequest, AgentSessionBranch } from '@tsynapse/api';

type Unknown = NonNullable<AgentSessionBranch['pullRequestUnknown']>;

export type Help = {
  readonly text: string;
  readonly command?: string;
  readonly link?: string;
};

export const gitHubProgram = 'https://cli.github.com';

const states = {
  open: t({ message: 'Open', context: 'a pull request is open' }),
  closed: t`Closed`,
  merged: t`Merged`,
} as const;
export const reviews = {
  approved: t`approved`,
  changes_wanted: t`changes wanted`,
  required: t`waits for a review`,
} as const;

export const notCommitted = (files: number) =>
  plural(files, { one: '# file not committed', other: '# files not committed' });

export const notPushed = (commits: number) =>
  plural(commits, { one: '# commit not pushed', other: '# commits not pushed' });

export function sentenceOf(parts: readonly string[]): string {
  const text = parts.join(', ');
  return text.charAt(0).toUpperCase() + text.slice(1);
}

function leftHere({ uncommitted = 0, unpushed }: AgentSessionBranch): readonly string[] {
  return [
    ...(uncommitted > 0 ? [notCommitted(uncommitted)] : []),
    ...(unpushed > 0 ? [notPushed(unpushed)] : []),
  ];
}

function nothingLeft({ uncommitted, pullRequestUnknown }: AgentSessionBranch): string {
  if (pullRequestUnknown === 'no_remote') return t`nowhere to push to`;
  return uncommitted === undefined ? t`every commit is pushed` : t`everything is pushed`;
}

export function branchText(branch: AgentSessionBranch): string {
  const { name, main, pullRequestUnknown } = branch;
  const left = leftHere(branch);
  const hasNone = name && name !== main && !pullRequestUnknown;
  return sentenceOf([
    ...(left.length > 0 ? left : [nothingLeft(branch)]),
    ...(hasNone ? [t`no pull request yet`] : []),
  ]);
}

export function checksText({
  passed,
  failed,
  running,
}: AgentPullRequest['checks']): readonly string[] {
  const all = passed + failed + running;
  if (all === 0) return [];
  if (failed > 0) {
    return [plural(all, { one: '# check failed', other: `${failed} of # checks failed` })];
  }
  if (running > 0) {
    return [plural(all, { one: '# check runs', other: `${running} of # checks still run` })];
  }
  return [plural(all, { one: '# check passed', other: '# checks passed' })];
}

export function pullRequestProblem({
  state,
  conflicts,
  base,
  checks,
}: AgentPullRequest): string | undefined {
  if (state !== 'open') return undefined;
  const problems = [
    ...(checks.failed > 0 ? checksText(checks) : []),
    ...(conflicts ? [t`conflicts with ${base}`] : []),
  ];
  return problems.length > 0 ? sentenceOf(problems) : undefined;
}

export function pullRequestText(
  { state, draft, review, checks }: AgentPullRequest,
  branch: AgentSessionBranch,
): string {
  const isOpen = state === 'open';
  return sentenceOf([
    isOpen && draft ? t`Draft` : states[state],
    ...(isOpen && review ? [reviews[review]] : []),
    ...(isOpen && checks.failed === 0 ? checksText(checks) : []),
    ...leftHere(branch),
  ]);
}

const helps: Readonly<Partial<Record<Unknown, (computer: string) => Help>>> = {
  signed_out: (computer) => ({
    text: t`To see its pull request here, run this once in a terminal on ${computer}:`,
    command: 'gh auth login',
  }),
  no_program: (computer) => ({
    text: t`To see its pull request here, install the GitHub CLI on ${computer} and run gh auth login.`,
    link: gitHubProgram,
  }),
  no_access: (computer) => ({
    text: t`The GitHub account on ${computer} cannot see this repository, so its pull request is not known.`,
  }),
  unreachable: () => ({ text: t`GitHub did not answer, so its pull request is not known.` }),
};

export function helpFor(unknown: Unknown | undefined, computer: string): Help | undefined {
  return unknown && helps[unknown]?.(computer);
}
