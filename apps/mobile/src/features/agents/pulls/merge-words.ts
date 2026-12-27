import { plural } from '@lingui/core/macro';
import type { AgentPullRequestDone, AgentWholePullRequest } from '@tsynapse/api';

import { checksText, reviews, sentenceOf } from '../publish/branch-words';
import { shortTime } from '@/time/format-time';

import { revealHidden } from '../text/plain-text';

import type { LoadedPullRequest } from './pull-changes';

type Hindrance = NonNullable<AgentPullRequestDone['hindrance']>;
type Method = NonNullable<AgentWholePullRequest['merge']['method']>;

const held: Readonly<Partial<Record<Hindrance, string>>> = {
  draft: 'A draft cannot be merged yet.',
  conflicts: 'It can be merged when its conflicts are solved.',
  behind: 'Its branch has to take in the newest changes first.',
  blocked:
    'A rule of the repository holds the merge back, for example a review or a check that is missing.',
  queue: 'This repository merges through a queue, which only GitHub can add to.',
};

export const isMergeOffered = ({ state, merge }: AgentWholePullRequest): boolean =>
  state === 'open' && merge.method !== undefined && merge.hindrance !== 'no_right';

export function whatHoldsBack({ merge }: AgentWholePullRequest): string | undefined {
  if (merge.command) return undefined;
  return merge.hindrance && held[merge.hindrance];
}

const now: Readonly<Partial<Record<Hindrance, string>>> = {
  ...held,
  ended: 'It was merged or closed in the meantime.',
  moved: 'Something was pushed after this page was loaded. Look at it once more.',
  no_right: 'The login of the GitHub CLI may not merge here.',
  unknown: 'GitHub still looks whether it can be merged. Try again in a moment.',
};

export const whyNotDone = ({ hindrance, said }: AgentPullRequestDone): string =>
  (hindrance && now[hindrance]) ??
  (said ? `GitHub says: ${revealHidden(said)}` : 'GitHub refused.');

const ways: Readonly<Record<Method, (commits: number, from: string, into: string) => string>> = {
  merge: (commits, from, into) =>
    plural(commits, {
      one: `The commit of ${from} goes into ${into} with a merge commit.`,
      other: `# commits of ${from} go into ${into} with a merge commit.`,
    }),
  squash: (commits, from, into) =>
    plural(commits, {
      one: `The commit of ${from} becomes one commit on ${into}.`,
      other: `# commits of ${from} become one commit on ${into}.`,
    }),
  rebase: (commits, from, into) =>
    plural(commits, {
      one: `The commit of ${from} is put on top of ${into}.`,
      other: `# commits of ${from} are put on top of ${into}.`,
    }),
};

function wayText({ merge, commitsInAll, branch, base }: AgentWholePullRequest): string {
  return ways[merge.method ?? 'merge'](commitsInAll, revealHidden(branch), revealHidden(base));
}

const loginText = (computer: string) => `It is done with the GitHub login of ${computer}.`;

export function mergeText(pull: AgentWholePullRequest, computer: string): string {
  const { checks, review } = pull;
  const open = [
    ...(checks.failed + checks.running > 0 ? checksText(checks) : []),
    ...(review && review !== 'approved' ? [reviews[review]] : []),
  ];
  return [wayText(pull), open.length > 0 ? `${sentenceOf(open)}.` : '', loginText(computer)]
    .filter(Boolean)
    .join('\n\n');
}

type Waiting = Pick<LoadedPullRequest, 'mergeWhenReady'> & AgentWholePullRequest;

export function whenReadyText(pull: Waiting, computer: string): string {
  const { waitsFor, atGitHub } = pull.mergeWhenReady ?? {};
  const later = atGitHub
    ? 'GitHub does it once the rules of the repository are met.'
    : 'It happens once every check passed and no review or discussion is open.';
  return [
    wayText(pull),
    waitsFor
      ? `${later} What is pushed until then goes along.`
      : 'Nothing holds it back now, so it happens in a moment.',
    loginText(computer),
  ].join('\n\n');
}

type Missing = NonNullable<NonNullable<LoadedPullRequest['mergeWhenReady']>['waitsFor']>;

const waits: Readonly<Partial<Record<Missing, (pull: AgentWholePullRequest) => string>>> = {
  draft: () => 'Waits: it is a draft',
  conflicts: () => 'Waits: its conflicts are not solved',
  checks_failed: ({ checks }) => `Waits: ${checksText(checks).join('')}`,
  checks_running: ({ checks }) => `Waits: ${checksText(checks).join('')}`,
  changes_wanted: () => 'Waits: a review wants changes',
  review: () => 'Waits: a review is missing',
  discussions: () => 'Waits: a discussion is open',
  behind: ({ base }) => `Waits: it is behind ${revealHidden(base)}`,
  blocked: () => 'Waits: a rule of GitHub holds it back',
  checks_missing: () => 'Waits: checks have not begun yet',
  quiet: () => 'Merges in a few minutes',
  repair: () => 'Waits: an agent repairs it',
};

type TurnedOn = { readonly by?: string | undefined; readonly since?: string | undefined };

export const turnedOnText = ({ by, since }: TurnedOn, now: number): string =>
  by && since ? `Turned on by ${revealHidden(by)}, ${shortTime(since, now)}` : '';

export function whenReadyHint(pull: Waiting, now: number): string {
  const { on, by, since, atGitHub, waitsFor = 'quiet' } = pull.mergeWhenReady ?? { on: false };
  if (!on) {
    return pull.merge.command ? 'Has its own merge command' : 'Once checks and reviews are done';
  }
  const state = atGitHub
    ? 'GitHub merges it by its rules'
    : (waits[waitsFor]?.(pull) ?? 'Waits: GitHub still looks');
  return [state, turnedOnText({ by, since }, now)].filter(Boolean).join('\n');
}
