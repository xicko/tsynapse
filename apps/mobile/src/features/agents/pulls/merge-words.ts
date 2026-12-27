import type { AgentPullRequestDone, AgentWholePullRequest } from '@tsynapse/api';

import { checksText, reviews, sentenceOf } from '../publish/branch-words';
import { revealHidden } from '../text/plain-text';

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

const ways: Readonly<Record<Method, (commits: string, from: string, into: string) => string>> = {
  merge: (commits, from, into) => `${commits} of ${from} go into ${into} with a merge commit.`,
  squash: (commits, from, into) => `${commits} of ${from} become one commit on ${into}.`,
  rebase: (commits, from, into) => `${commits} of ${from} are put on top of ${into}.`,
};

export function mergeText(pull: AgentWholePullRequest, computer: string): string {
  const { merge, commitsInAll, branch, base, checks, review } = pull;
  const commits =
    commitsInAll === 1 ? 'The commit' : `${commitsInAll.toLocaleString('en')} commits`;
  const open = [
    ...(checks.failed + checks.running > 0 ? checksText(checks) : []),
    ...(review && review !== 'approved' ? [reviews[review]] : []),
  ];
  return [
    ways[merge.method ?? 'merge'](commits, revealHidden(branch), revealHidden(base)),
    open.length > 0 ? `${sentenceOf(open)}.` : '',
    `It is done with the GitHub login of ${computer}.`,
  ]
    .filter(Boolean)
    .join('\n\n');
}
