import { plural, t } from '@lingui/core/macro';
import type { showToast } from '@tsynapse/ui';

import { formatBytes } from '@/features/files/file-facts';
import { sentence } from '@/sentences/sentence';
import { clockTime, timeAgo } from '@/time/format-time';

import type { Job, JobKind } from './provider';
import { here, partsOf } from './spot';

type Told = Parameters<typeof showToast>[0];

const ends: readonly Job['state'][] = ['done', 'failed', 'stopped'];

const onThisPhone = 1_000;
const besideTheEvents = 10_000;

export const lookEvery = (deviceId: string): number =>
  deviceId === here ? onThisPhone : besideTheEvents;

export const hasEnded = ({ state }: Job): boolean => ends.includes(state);

export function runningTitle({ kind, itemCount }: Job): string {
  switch (kind) {
    case 'copy':
      return plural(itemCount, { one: 'Copying # item', other: 'Copying # items' });
    case 'move':
      return plural(itemCount, { one: 'Moving # item', other: 'Moving # items' });
    case 'restore':
      return plural(itemCount, { one: 'Putting back # item', other: 'Putting back # items' });
    case 'trash':
    case 'delete':
      return plural(itemCount, { one: 'Deleting # item', other: 'Deleting # items' });
    case 'zip':
      return plural(itemCount, { one: 'Packing # item', other: 'Packing # items' });
    case 'unzip':
      return plural(itemCount, { one: 'Unpacking # archive', other: 'Unpacking # archives' });
    case 'measure':
      return plural(itemCount, { one: 'Working on # item', other: 'Working on # items' });
  }
}

export function percentOf({ doneBytes, bytes, doneFiles, files }: Job): number | undefined {
  if (bytes) return Math.min(100, (doneBytes / bytes) * 100);
  return files ? Math.min(100, (doneFiles / files) * 100) : undefined;
}

export function progressOf(job: Job): string {
  const { state, isAway, doneBytes, bytes, doneFiles, files } = job;
  if (isAway && state !== 'asks') return t`No answer, tries again`;
  if (state === 'waiting') return t`Waits for its turn`;
  if (state === 'asks') return t`Waits for your answer`;
  if (bytes) return t`${{ done: formatBytes(doneBytes) }} of ${{ all: formatBytes(bytes) }}`;
  return files ? t`${doneFiles} of ${files} files` : t`Counting…`;
}

export function nothingDone(kind: JobKind): string {
  switch (kind) {
    case 'copy':
      return t`Nothing was copied`;
    case 'move':
      return t`Nothing was moved`;
    case 'zip':
      return t`Could not make the zip`;
    case 'unzip':
      return t`Could not unpack it`;
    case 'restore':
      return t`Nothing was put back`;
    case 'trash':
    case 'delete':
    case 'measure':
      return t`Nothing was deleted`;
  }
}

const makesNew: readonly JobKind[] = ['zip', 'unzip'];
const takesAway: readonly JobKind[] = ['move', 'trash'];

export const notUndone = (kind: JobKind): string =>
  takesAway.includes(kind) ? t`Nothing was brought back` : t`Could not undo it`;

const areBack = (itemCount: number): string =>
  plural(itemCount, { one: '# item is back', other: '# items are back' });

function doneTitle({ kind, itemCount }: Job): string {
  switch (kind) {
    case 'copy':
      return plural(itemCount, { one: '# item copied', other: '# items copied' });
    case 'move':
      return plural(itemCount, { one: '# item moved', other: '# items moved' });
    case 'trash':
      return plural(itemCount, {
        one: '# item is in the trash',
        other: '# items are in the trash',
      });
    case 'restore':
      return areBack(itemCount);
    case 'zip':
      return plural(itemCount, { one: '# item packed', other: '# items packed' });
    case 'unzip':
      return plural(itemCount, { one: '# archive unpacked', other: '# archives unpacked' });
    case 'delete':
    case 'measure':
      return plural(itemCount, { one: '# item deleted', other: '# items deleted' });
  }
}

function partlyDone(kind: JobKind): string {
  switch (kind) {
    case 'copy':
      return t`Some items copied`;
    case 'move':
      return t`Some items moved`;
    case 'trash':
      return t`Some items are in the trash`;
    case 'restore':
      return t`Some items are back`;
    case 'zip':
      return t`Some items packed`;
    case 'unzip':
      return t`Partly unpacked`;
    case 'delete':
    case 'measure':
      return t`Some items deleted`;
  }
}

export const whatItDid = (job: Job): string =>
  job.state === 'done' && job.problemCount === 0 ? doneTitle(job) : partlyDone(job.kind);

export const whenAndWhat = ({ names, endedAt, startedAt }: Job, now: number): string =>
  [timeAgo(endedAt ?? startedAt, now), names.join(', ')].filter(Boolean).join(' · ');

const endedAtOf = ({ endedAt, startedAt }: Job): number => Date.parse(endedAt ?? startedAt);

export const newestFirst = (jobs: readonly Job[]): readonly Job[] =>
  [...jobs].sort((one, other) => endedAtOf(other) - endedAtOf(one));

export const beganAfter = (one: Job, other: Job): boolean =>
  Date.parse(one.startedAt) > endedAtOf(other);

export const endingOf = ({ id, endedAt = '' }: Job): string => `${id} ${endedAt}`;

export const canBeTakenBack = (job: Job): boolean => job.canUndo && hasEnded(job);

export const lastChanges = (jobs: readonly Job[]): readonly Job[] =>
  newestFirst(jobs.filter((job) => canBeTakenBack(job) || hasFailed(job)));

export const hasFailed = (job: Job): boolean =>
  hasEnded(job) && job.kind !== 'measure' && (job.state === 'failed' || job.canRetry === true);

export const kindUndoneBy = ({ undoes }: Job, jobs: readonly Job[]): JobKind | undefined =>
  undoes === undefined ? undefined : (jobs.find(({ id }) => id === undoes)?.kind ?? 'copy');

function whyNot({ problems }: Job, title?: string): string | undefined {
  const [first] = problems;
  if (!first) return undefined;
  const name = partsOf(first.path).at(-1);
  const reason = sentence(first.reason);
  return name === undefined || title?.includes(name) ? reason : `${name}: ${reason}`;
}

function leftOut({ kind, problemCount }: Job, undoes: JobKind | undefined): string {
  if (kind === 'copy' && !undoes) {
    return plural(problemCount, {
      one: '# item was not copied',
      other: '# items were not copied',
    });
  }
  if (makesNew.includes(kind) && !undoes) {
    return plural(problemCount, { one: '# item was left out', other: '# items were left out' });
  }
  return plural(problemCount, {
    one: '# item stayed where it was',
    other: '# items stayed where they were',
  });
}

function undoneTitle(undoes: JobKind, { itemCount }: Job): string {
  return takesAway.includes(undoes) ? areBack(itemCount) : t`Undone`;
}

function notDone(kind: JobKind, name: string): string {
  switch (kind) {
    case 'copy':
      return t`“${name}” was not copied`;
    case 'move':
      return t`“${name}” was not moved`;
    case 'zip':
      return nothingDone(kind);
    case 'unzip':
      return t`“${name}” was not unpacked`;
    case 'restore':
      return t`“${name}” was not put back`;
    case 'trash':
    case 'delete':
    case 'measure':
      return t`“${name}” was not deleted`;
  }
}

function failedTitle(job: Job, undoes: JobKind | undefined): string {
  const { kind, doneFiles, itemCount, names } = job;
  if (doneFiles > 0) return undoes ? t`Only partly undone` : partlyDone(kind);
  if (undoes) return notUndone(undoes);
  const [name] = names;
  return itemCount === 1 && name ? notDone(kind, name) : nothingDone(kind);
}

export function whatFailed(job: Job, undoes: JobKind | undefined, now: number) {
  const title = job.state === 'failed' ? failedTitle(job, undoes) : leftOut(job, undoes);
  const at = clockTime(job.endedAt ?? job.startedAt, now);
  return { title, detail: [at, whyNot(job, title)].filter(Boolean).join(' · ') };
}

export function endOf(job: Job, undoes: JobKind | undefined): Told {
  const { state, kind, problemCount } = job;
  if (state === 'stopped') {
    const leaves = kind === 'zip' ? t`No zip was made.` : t`What was finished stays.`;
    return { title: t`Stopped`, message: leaves, tone: 'info' };
  }
  if (state === 'failed') {
    const title = failedTitle(job, undoes);
    return { title, message: whyNot(job, title), tone: 'error' };
  }
  if (problemCount === 0) return { title: undoes ? undoneTitle(undoes, job) : doneTitle(job) };
  return { title: leftOut(job, undoes), message: whyNot(job), tone: 'warning' };
}
