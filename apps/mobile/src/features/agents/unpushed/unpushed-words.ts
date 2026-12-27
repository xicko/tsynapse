import { plural } from '@lingui/core/macro';
import type { UnfinishedCode, UnfinishedCodeList } from '@tsynapse/api';

import { timeAgo } from '@/time/format-time';

import { notCommitted, notPushed, sentenceOf } from '../publish/branch-words';
import { revealHidden } from '../text/plain-text';

export type RepositoryWork = {
  readonly path: string;
  readonly work: readonly UnfinishedCode[];
};

export const lastPart = (path: string) => path.split(/[\\/]/).findLast(Boolean) ?? path;

export const nameOf = ({ branch, folder, repository }: UnfinishedCode) =>
  revealHidden(branch ?? `${lastPart(folder ?? repository)}, on no branch`);

export const keyOf = ({ repository, folder = '', branch = '' }: UnfinishedCode) =>
  [repository, folder, branch].join('\n');

export function byRepository(items: readonly UnfinishedCode[]): readonly RepositoryWork[] {
  const paths = [...new Set(items.map(({ repository }) => repository))];
  return paths.map((path) => ({
    path,
    work: items.filter(({ repository }) => repository === path),
  }));
}

const onlyHere = (files: number) =>
  plural(files, { one: '# file only here', other: '# files only here' });

export function workText(work: UnfinishedCode, now: number): string {
  const { folder, files, commits, hasRemote, wasPushed, changedAt, pushedAs, leftOut } = work;
  const ago = timeAgo(changedAt, now);
  if (pushedAs) {
    const staying = leftOut ? [onlyHere(leftOut)] : [];
    return `${sentenceOf([`pushed as ${revealHidden(pushedAs)}`, ...staying])} · ${ago}`;
  }
  const isUncounted = folder && hasRemote && files === undefined && commits === undefined;
  const text = sentenceOf([
    ...(hasRemote ? [] : ['only on this computer']),
    ...(files ? [notCommitted(files)] : []),
    ...(isUncounted ? ['not counted in time'] : []),
    ...(folder && files === undefined && !isUncounted ? ['files not counted'] : []),
    ...(commits ? [notPushed(commits)] : []),
    ...(hasRemote && commits === undefined && !isUncounted ? ['commits not counted'] : []),
    ...(folder ? [] : ['in no folder']),
    ...(wasPushed ? ['deleted on the remote'] : []),
  ]);
  return `${text} · ${ago}`;
}

const obstacles = {
  no_git: 'Git is not installed there.',
  unreadable: 'Git did not answer there.',
} as const;

export function whatIsMissing(found: UnfinishedCodeList): string | undefined {
  const { obstacle, unread, moreBranches, complete } = found;
  if (obstacle) return obstacles[obstacle];
  const notes = [
    ...(unread.length > 0
      ? [`Could not read ${unread.map((path) => revealHidden(lastPart(path))).join(', ')}.`]
      : []),
    ...(moreBranches > 0
      ? [
          plural(moreBranches, {
            one: '# older branch is not shown.',
            other: '# older branches are not shown.',
          }),
        ]
      : []),
    ...(!complete && unread.length === 0 ? ['There was no time to look at everything.'] : []),
  ];
  return notes.length > 0 ? notes.join(' ') : undefined;
}

export function shortAnswer({ items, obstacle, complete }: UnfinishedCodeList): string {
  if (obstacle) return 'Not looked at';
  const left = items.filter(({ pushedAs }) => !pushedAs).length;
  if (left > 0) return `${left} not pushed`;
  return complete ? 'Everything is pushed' : 'Not all looked at';
}
