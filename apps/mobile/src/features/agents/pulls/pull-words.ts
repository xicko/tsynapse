import { t } from '@lingui/core/macro';
import type {
  AgentCheckRun,
  AgentOpenPullRequest,
  AgentPullRequestList,
  AgentPullRequestRemark,
} from '@tsynapse/api';

import { revealHidden } from '@/components/plain-text';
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

export type Obstacle = NonNullable<AgentPullRequestList['obstacle']>;

export type Told = { readonly title: string; readonly message?: string; readonly help?: Help };

const elsewhere = t`Only repositories on github.com can be shown.`;

const told: Readonly<Record<Obstacle, (computer: string) => Told>> = {
  signed_out: (computer) => ({
    title: t`Log in to GitHub on ${computer} once`,
    help: {
      text: t`The pull requests come through the GitHub CLI there. Run this in a terminal:`,
      command: 'gh auth login',
    },
  }),
  no_program: (computer) => ({
    title: t`${computer} has no GitHub CLI`,
    help: {
      text: t`The pull requests come through it. Install it there and log in with gh auth login.`,
      link: gitHubProgram,
    },
  }),
  older_computer: computerNeedsUpdate,
  no_access: (computer) => ({
    title: t`This repository is hidden from that account`,
    message: t`The GitHub account on ${computer} cannot see it. Log in there with one that can.`,
  }),
  unreachable: () => ({ title: t`GitHub did not answer` }),
  no_git: (computer) => ({
    title: t`Git is not installed on ${computer}`,
    message: t`It says where the repository of the project is.`,
  }),
  slow: (computer) => ({ title: t`${computer} did not answer in time` }),
  unreadable: (computer) => ({
    title: t`Git could not read the repository`,
    message: t`Check it on ${computer} with git status.`,
  }),
  above: () => ({
    title: t`The repository is out of reach`,
    message: t`It begins above the folders where agents may work.`,
  }),
  no_folder: (computer) => ({
    title: t`The folder no longer exists`,
    message: t`It was moved or deleted on ${computer}.`,
  }),
  no_repository: () => ({ title: t`This project has no Git repository` }),
  no_remote: () => ({
    title: t`This repository is only on the computer`,
    message: t`It has no address to push to, so it has no pull requests.`,
  }),
  other_host: () => ({ title: t`This repository is not on GitHub`, message: elsewhere }),
  no_computer: () => ({
    title: t`No computer of this project is connected`,
    message: t`The pull requests come through one. They show up when it is back.`,
  }),
};

export const obstacleTold = (obstacle: Obstacle, computer: string): Told =>
  told[obstacle](computer);

export const isOnGitHub = (repository: string | undefined): boolean =>
  /^(ssh\.)?github\.com\//.test(repository ?? '');

const endings = { merged: t`Merged`, closed: t`Closed without a merge` } as const;

export function standingText({ state, draft, review, checks }: AgentOpenPullRequest): string {
  if (state !== 'open') return endings[state];
  return sentenceOf([
    ...(draft ? [t`draft`] : []),
    ...(review ? [reviews[review]] : []),
    ...(checks.failed === 0 ? checksText(checks) : []),
  ]);
}

const linesText = ({ added, removed }: AgentOpenPullRequest) =>
  `+${added.toLocaleString('en')} −${removed.toLocaleString('en')}`;

export function pullDetail(pull: AgentOpenPullRequest, now: number): string {
  const about = [
    pull.author ?? t`A deleted account`,
    shortTime(pull.changedAt, now),
    linesText(pull),
  ];
  return [standingText(pull), revealHidden(about.join(' · '))].filter(Boolean).join('\n');
}

export function openText({ total, items }: AgentPullRequestList): string {
  if (total === 0) return t`None is open`;
  const failing = items.filter((pull) => pullRequestProblem(pull)).length;
  const count = total.toLocaleString('en');
  if (failing === 0) return t`${count} open`;
  return total > items.length
    ? t`${count} open, ${failing} or more with a problem`
    : t`${count} open, ${failing} with a problem`;
}

const checkOrder: readonly AgentCheckRun['state'][] = ['failed', 'running', 'passed', 'skipped'];

export const checksInOrder = (runs: readonly AgentCheckRun[]): readonly AgentCheckRun[] =>
  checkOrder.flatMap((state) => runs.filter((run) => run.state === state));

export const isOpenCheck = ({ state }: AgentCheckRun): boolean =>
  state === 'failed' || state === 'running';

type Review = NonNullable<AgentPullRequestRemark['review']>;

const said: Readonly<Record<Review, (name: string) => string>> = {
  approved: (name) => t`${name} approved`,
  changes_wanted: (name) => t`${name} wants changes`,
  commented: (name) => t`${name} reviewed`,
  dismissed: (name) => t`${name} reviewed, and the review was dismissed`,
};

export function remarkTitle({ author, review }: AgentPullRequestRemark): string {
  const name = revealHidden(author ?? t`A deleted account`);
  return review ? said[review](name) : name;
}

const hiddenNote = /<!--[\s\S]*?(?:-->|$)/g;
const foldingTags = /<\/?(?:details|summary)[^>]*>/gi;

export function withoutNotes(markdown: string): { readonly text: string; readonly notes: number } {
  const notes = markdown.match(hiddenNote)?.length ?? 0;
  return { text: markdown.replace(hiddenNote, '').replace(foldingTags, '\n').trim(), notes };
}
