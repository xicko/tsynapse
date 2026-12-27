import { plural, t } from '@lingui/core/macro';
import type { UnfinishedCode, UnfinishedCodeList } from '@tsynapse/api';

import { revealHidden } from '@/components/plain-text';
import { timeAgo } from '@/time/format-time';

import { notCommitted, notPushed, sentenceOf } from '../publish/branch-words';

export type RepositoryWork = {
  readonly path: string;
  readonly work: readonly UnfinishedCode[];
};

export const lastPart = (path: string) => path.split(/[\\/]/).findLast(Boolean) ?? path;

export function nameOf({ branch, folder, repository }: UnfinishedCode): string {
  const name = lastPart(folder ?? repository);
  return revealHidden(branch ?? t`${name}, on no branch`);
}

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
    const target = revealHidden(pushedAs);
    return `${sentenceOf([t`pushed as ${target}`, ...staying])} · ${ago}`;
  }
  const isUncounted = folder && hasRemote && files === undefined && commits === undefined;
  const text = sentenceOf([
    ...(hasRemote ? [] : [t`only on this computer`]),
    ...(files ? [notCommitted(files)] : []),
    ...(isUncounted ? [t`not counted in time`] : []),
    ...(folder && files === undefined && !isUncounted ? [t`files not counted`] : []),
    ...(commits ? [notPushed(commits)] : []),
    ...(hasRemote && commits === undefined && !isUncounted ? [t`commits not counted`] : []),
    ...(folder ? [] : [t`in no folder`]),
    ...(wasPushed ? [t`deleted on the remote`] : []),
  ]);
  return `${text} · ${ago}`;
}

const obstacles = {
  no_git: t`Git is not installed there.`,
  unreadable: t`Git did not answer there.`,
} as const;

export function whatIsMissing(found: UnfinishedCodeList): string | undefined {
  const { obstacle, unread, moreBranches, complete } = found;
  if (obstacle) return obstacles[obstacle];
  const names = unread.map((path) => revealHidden(lastPart(path))).join(', ');
  const notes = [
    ...(names ? [t`Could not read ${names}.`] : []),
    ...(moreBranches > 0
      ? [
          plural(moreBranches, {
            one: '# older branch is not shown.',
            other: '# older branches are not shown.',
          }),
        ]
      : []),
    ...(!complete && unread.length === 0 ? [t`There was no time to look at everything.`] : []),
  ];
  return notes.length > 0 ? notes.join(' ') : undefined;
}

export function shortAnswer({ items, obstacle, complete }: UnfinishedCodeList): string {
  if (obstacle) return t`Not looked at`;
  const left = items.filter(({ pushedAs }) => !pushedAs).length;
  if (left > 0) return t`${left} not pushed`;
  return complete ? t`Everything is pushed` : t`Not all looked at`;
}
