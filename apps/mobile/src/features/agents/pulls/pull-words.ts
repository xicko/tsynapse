import type {
  AgentCheckRun,
  AgentOpenPullRequest,
  AgentPullRequestList,
  AgentPullRequestRemark,
} from '@tsynapse/api';

import { computerNeedsUpdate } from '@/hub/needs-update';
import { shortTime } from '@/time/format-time';

import {
  checksText,
  gitHubProgram,
  pullRequestProblem,
  reviews,
  sentenceOf,
  type Help,
} from '../publish/branch-words';
import { revealHidden } from '../text/plain-text';

export type Obstacle = NonNullable<AgentPullRequestList['obstacle']>;

export type Told = { readonly title: string; readonly message?: string; readonly help?: Help };

const elsewhere = 'Only repositories on github.com can be shown.';

const told: Readonly<Record<Obstacle, (computer: string) => Told>> = {
  signed_out: (computer) => ({
    title: `Sign in to GitHub on ${computer} once`,
    help: {
      text: 'The pull requests come through the GitHub CLI there. Run this in a terminal:',
      command: 'gh auth login',
    },
  }),
  no_program: (computer) => ({
    title: `${computer} has no GitHub CLI`,
    help: {
      text: 'The pull requests come through it. Install it there and sign in with gh auth login.',
      link: gitHubProgram,
    },
  }),
  older_computer: computerNeedsUpdate,
  no_access: (computer) => ({
    title: 'This repository is hidden from that login',
    message: `The GitHub account on ${computer} cannot see it. Sign in there with one that can.`,
  }),
  unreachable: () => ({ title: 'GitHub did not answer' }),
  no_git: (computer) => ({
    title: `Git is not installed on ${computer}`,
    message: 'It tells where the repository of the project is.',
  }),
  slow: (computer) => ({ title: `${computer} did not answer in time` }),
  unreadable: (computer) => ({
    title: 'Git could not read the repository',
    message: `Look on ${computer} with git status.`,
  }),
  above: () => ({
    title: 'The repository is out of reach',
    message: 'It begins above the folders where agents may work.',
  }),
  no_folder: (computer) => ({
    title: 'The folder is gone',
    message: `It was moved or deleted on ${computer}.`,
  }),
  no_repository: () => ({ title: 'This project has no Git repository' }),
  no_remote: () => ({
    title: 'This repository is only on the computer',
    message: 'It has no address to push to, so it has no pull requests.',
  }),
  other_host: () => ({ title: 'This repository is not on GitHub', message: elsewhere }),
  no_computer: () => ({
    title: 'No computer of this project is connected',
    message: 'The pull requests come through one. They show up when it is back.',
  }),
};

export const obstacleTold = (obstacle: Obstacle, computer: string): Told =>
  told[obstacle](computer);

export const isOnGitHub = (repository: string | undefined): boolean =>
  /^(ssh\.)?github\.com\//.test(repository ?? '');

const endings = { merged: 'Merged', closed: 'Closed without a merge' } as const;

export function standingText({ state, draft, review, checks }: AgentOpenPullRequest): string {
  if (state !== 'open') return endings[state];
  return sentenceOf([
    ...(draft ? ['draft'] : []),
    ...(review ? [reviews[review]] : []),
    ...(checks.failed === 0 ? checksText(checks) : []),
  ]);
}

const linesText = ({ added, removed }: AgentOpenPullRequest) =>
  `+${added.toLocaleString('en')} −${removed.toLocaleString('en')}`;

export function pullDetail(pull: AgentOpenPullRequest, now: number): string {
  const about = [
    pull.author ?? 'A deleted account',
    shortTime(pull.changedAt, now),
    linesText(pull),
  ];
  return [standingText(pull), revealHidden(about.join(' · '))].filter(Boolean).join('\n');
}

export function openText({ total, items }: AgentPullRequestList): string {
  if (total === 0) return 'None is open';
  const failing = items.filter((pull) => pullRequestProblem(pull)).length;
  const more = total > items.length ? ' or more' : '';
  const open = `${total.toLocaleString('en')} open`;
  return failing > 0 ? `${open}, ${failing}${more} with a problem` : open;
}

const checkOrder: readonly AgentCheckRun['state'][] = ['failed', 'running', 'passed', 'skipped'];

export const checksInOrder = (runs: readonly AgentCheckRun[]): readonly AgentCheckRun[] =>
  checkOrder.flatMap((state) => runs.filter((run) => run.state === state));

export const isOpenCheck = ({ state }: AgentCheckRun): boolean =>
  state === 'failed' || state === 'running';

const said = {
  approved: 'approved',
  changes_wanted: 'wants changes',
  commented: 'reviewed',
  dismissed: 'reviewed, and the review was dismissed',
} as const;

export const remarkTitle = ({ author, review }: AgentPullRequestRemark): string =>
  [revealHidden(author ?? 'A deleted account'), review ? said[review] : '']
    .filter(Boolean)
    .join(' ');

const hiddenNote = /<!--[\s\S]*?(?:-->|$)/g;
const foldingTags = /<\/?(?:details|summary)[^>]*>/gi;

export function withoutNotes(markdown: string): { readonly text: string; readonly notes: number } {
  const notes = markdown.match(hiddenNote)?.length ?? 0;
  return { text: markdown.replace(hiddenNote, '').replace(foldingTags, '\n').trim(), notes };
}
