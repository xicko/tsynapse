import { plural, t } from '@lingui/core/macro';
import type { AgentPullRequestDone, AgentWholePullRequest } from '@tsynapse/api';

import { checksText, reviews, sentenceOf } from '../publish/branch-words';
import { revealHidden } from '@/components/plain-text';
import { shortTime } from '@/time/format-time';

import type { LoadedPullRequest } from './pull-changes';

type Hindrance = NonNullable<AgentPullRequestDone['hindrance']>;
type Method = NonNullable<AgentWholePullRequest['merge']['method']>;

const held: Readonly<Partial<Record<Hindrance, string>>> = {
  draft: t`A draft cannot be merged yet.`,
  conflicts: t`It can be merged when its conflicts are solved.`,
  behind: t`Its branch has to take in the newest changes first.`,
  blocked: t`A rule of the repository holds the merge back, for example a review or a check that is missing.`,
  queue: t`This repository merges through a queue, which only GitHub can add to.`,
};

export const isMergeOffered = ({ state, merge }: AgentWholePullRequest): boolean =>
  state === 'open' && merge.method !== undefined && merge.hindrance !== 'no_right';

export function whatHoldsBack({ merge }: AgentWholePullRequest): string | undefined {
  if (merge.command) return undefined;
  return merge.hindrance && held[merge.hindrance];
}

const now: Readonly<Partial<Record<Hindrance, string>>> = {
  ...held,
  ended: t`It was merged or closed in the meantime.`,
  moved: t`Something was pushed after this page was loaded. Look at it once more.`,
  no_right: t`The login of the GitHub CLI may not merge here.`,
  unknown: t`GitHub still looks whether it can be merged. Try again in a moment.`,
};

export const whyNotDone = ({ hindrance, said }: AgentPullRequestDone): string =>
  (hindrance && now[hindrance]) ??
  (said ? t`GitHub says: ${revealHidden(said)}` : t`GitHub refused.`);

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

const loginText = (computer: string) => t`It is done with the GitHub login of ${computer}.`;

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
    ? t`GitHub does it once the rules of the repository are met.`
    : t`It happens once every check passed and no review or discussion is open.`;
  return [
    wayText(pull),
    waitsFor
      ? `${later} ${t`What is pushed until then is merged, too.`}`
      : t`Nothing holds it back now, so it happens in a moment.`,
    loginText(computer),
  ].join('\n\n');
}

type Missing = NonNullable<NonNullable<LoadedPullRequest['mergeWhenReady']>['waitsFor']>;

function waitsForChecks(pull: AgentWholePullRequest): string {
  const checks = checksText(pull.checks).join('');
  return t`Waits: ${checks}`;
}

const waits: Readonly<Partial<Record<Missing, (pull: AgentWholePullRequest) => string>>> = {
  draft: () => t`Waits: it is a draft`,
  conflicts: () => t`Waits: its conflicts are not solved`,
  checks_failed: waitsForChecks,
  checks_running: waitsForChecks,
  changes_wanted: () => t`Waits: a review wants changes`,
  review: () => t`Waits: a review is missing`,
  discussions: () => t`Waits: a discussion is open`,
  behind: ({ base }) => t`Waits: it is behind ${revealHidden(base)}`,
  blocked: () => t`Waits: a rule of GitHub holds it back`,
  checks_missing: () => t`Waits: checks have not begun yet`,
  quiet: () => t`Merges in a few minutes`,
  repair: () => t`Waits: an agent repairs it`,
};

type TurnedOn = { readonly by?: string | undefined; readonly since?: string | undefined };

export function turnedOnText({ by, since }: TurnedOn, now: number): string {
  if (!by || !since) return '';
  const name = revealHidden(by);
  const when = shortTime(since, now);
  return t`Turned on by ${name}, ${when}`;
}

export function whenReadyHint(pull: Waiting, now: number): string {
  const { on, by, since, atGitHub, waitsFor = 'quiet' } = pull.mergeWhenReady ?? { on: false };
  if (!on) {
    return pull.merge.command ? t`Has its own merge command` : t`Once checks and reviews are done`;
  }
  const state = atGitHub
    ? t`GitHub merges it by its rules`
    : (waits[waitsFor]?.(pull) ?? t`Waits: GitHub still looks`);
  return [state, turnedOnText({ by, since }, now)].filter(Boolean).join('\n');
}
