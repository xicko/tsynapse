import type { AgentPullRequest, AgentSessionBranch } from '@tsynapse/api';

import { filesText } from '../changes/counts';

type Unknown = NonNullable<AgentSessionBranch['pullRequestUnknown']>;

export type Help = {
  readonly text: string;
  readonly command?: string;
  readonly link?: string;
};

export const gitHubProgram = 'https://cli.github.com';

const states = { open: 'Open', closed: 'Closed', merged: 'Merged' } as const;
export const reviews = {
  approved: 'approved',
  changes_wanted: 'changes wanted',
  required: 'waits for a review',
} as const;

export const counted = (count: number, one: string, many: string) =>
  `${count.toLocaleString('en')} ${count === 1 ? one : many}`;

export function sentenceOf(parts: readonly string[]): string {
  const text = parts.join(', ');
  return text.charAt(0).toUpperCase() + text.slice(1);
}

function leftHere({ uncommitted = 0, unpushed }: AgentSessionBranch): readonly string[] {
  return [
    ...(uncommitted > 0 ? [`${filesText(uncommitted)} not committed`] : []),
    ...(unpushed > 0 ? [`${counted(unpushed, 'commit', 'commits')} not pushed`] : []),
  ];
}

function nothingLeft({ uncommitted, pullRequestUnknown }: AgentSessionBranch): string {
  if (pullRequestUnknown === 'no_remote') return 'nowhere to push to';
  return uncommitted === undefined ? 'every commit is pushed' : 'everything is pushed';
}

export function branchText(branch: AgentSessionBranch): string {
  const { name, main, pullRequestUnknown } = branch;
  const left = leftHere(branch);
  const hasNone = name && name !== main && !pullRequestUnknown;
  return sentenceOf([
    ...(left.length > 0 ? left : [nothingLeft(branch)]),
    ...(hasNone ? ['no pull request yet'] : []),
  ]);
}

export function checksText({
  passed,
  failed,
  running,
}: AgentPullRequest['checks']): readonly string[] {
  const all = passed + failed + running;
  if (all === 0) return [];
  const of = all === 1 ? '1 check' : `${failed || running} of ${all} checks`;
  if (failed > 0) return [`${of} failed`];
  if (running > 0) return [all === 1 ? '1 check runs' : `${of} still run`];
  return [`${counted(all, 'check', 'checks')} passed`];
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
    ...(conflicts ? [`conflicts with ${base}`] : []),
  ];
  return problems.length > 0 ? sentenceOf(problems) : undefined;
}

export function pullRequestText(
  { state, draft, review, checks }: AgentPullRequest,
  branch: AgentSessionBranch,
): string {
  const isOpen = state === 'open';
  return sentenceOf([
    isOpen && draft ? 'Draft' : states[state],
    ...(isOpen && review ? [reviews[review]] : []),
    ...(isOpen && checks.failed === 0 ? checksText(checks) : []),
    ...leftHere(branch),
  ]);
}

const helps: Readonly<Partial<Record<Unknown, (computer: string) => Help>>> = {
  signed_out: (computer) => ({
    text: `To see its pull request and checks here, sign in to GitHub on ${computer} once, with this command in a terminal there:`,
    command: 'gh auth login',
  }),
  no_program: (computer) => ({
    text: `To see its pull request and checks here, install the GitHub CLI on ${computer} and sign in with gh auth login.`,
    link: gitHubProgram,
  }),
  no_access: (computer) => ({
    text: `The GitHub login on ${computer} cannot see this repository, so its pull request is not known.`,
  }),
  unreachable: () => ({ text: 'GitHub did not answer, so its pull request is not known.' }),
};

export function helpFor(unknown: Unknown | undefined, computer: string): Help | undefined {
  return unknown && helps[unknown]?.(computer);
}
