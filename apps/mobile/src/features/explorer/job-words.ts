import { plural, t } from '@lingui/core/macro';
import type { showToast } from '@tsynapse/ui';

import { formatBytes } from '@/features/files/file-facts';
import { sentence } from '@/sentences/sentence';

import type { Job } from './provider';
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
    case 'trash':
    case 'delete':
      return plural(itemCount, { one: 'Deleting # item', other: 'Deleting # items' });
    case 'zip':
      return plural(itemCount, { one: 'Packing # item', other: 'Packing # items' });
    case 'unzip':
      return plural(itemCount, { one: 'Unpacking # zip', other: 'Unpacking # zips' });
    case 'measure':
      return plural(itemCount, { one: 'Working on # item', other: 'Working on # items' });
  }
}

export function percentOf({ doneBytes, bytes, doneFiles, files }: Job): number | undefined {
  if (bytes) return Math.min(100, (doneBytes / bytes) * 100);
  return files ? Math.min(100, (doneFiles / files) * 100) : undefined;
}

export function progressOf(job: Job): string {
  const { state, doneBytes, bytes, doneFiles, files } = job;
  if (state === 'waiting') return t`Waits for its turn`;
  if (state === 'asks') return t`Waits for your answer`;
  if (bytes) return t`${{ done: formatBytes(doneBytes) }} of ${{ all: formatBytes(bytes) }}`;
  return files ? t`${doneFiles} of ${files} files` : t`Counting…`;
}

export function nothingDone(kind: Job['kind']): string {
  switch (kind) {
    case 'copy':
      return t`Nothing was copied`;
    case 'move':
      return t`Nothing was moved`;
    case 'zip':
      return t`Could not make the zip`;
    case 'unzip':
      return t`Could not unpack it`;
    case 'trash':
    case 'delete':
    case 'measure':
      return t`Nothing was deleted`;
  }
}

const makesNew: readonly Job['kind'][] = ['zip', 'unzip'];

export const notUndone = (kind: Job['kind']): string =>
  makesNew.includes(kind) ? t`Could not undo it` : t`Nothing was brought back`;

function doneTitle({ kind, itemCount }: Job, bringsBack: boolean): string {
  if (bringsBack && makesNew.includes(kind)) return t`Undone`;
  if (bringsBack) return plural(itemCount, { one: '# item is back', other: '# items are back' });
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
    case 'zip':
      return plural(itemCount, { one: '# item packed', other: '# items packed' });
    case 'unzip':
      return plural(itemCount, { one: '# zip unpacked', other: '# zips unpacked' });
    case 'delete':
    case 'measure':
      return plural(itemCount, { one: '# item deleted', other: '# items deleted' });
  }
}

function whyNot({ problems }: Job): string | undefined {
  const [first] = problems;
  if (!first) return undefined;
  const name = partsOf(first.path).at(-1);
  const reason = sentence(first.reason);
  return name === undefined ? reason : `${name}: ${reason}`;
}

function leftOut({ kind, problemCount }: Job, bringsBack: boolean): string {
  if (kind === 'copy') {
    return plural(problemCount, {
      one: '# item was not copied',
      other: '# items were not copied',
    });
  }
  if (makesNew.includes(kind) && !bringsBack) {
    return plural(problemCount, { one: '# item was left out', other: '# items were left out' });
  }
  return plural(problemCount, {
    one: '# item stayed where it was',
    other: '# items stayed where they were',
  });
}

export function endOf(job: Job, bringsBack: boolean): Told {
  const { state, kind, problemCount } = job;
  if (state === 'stopped') {
    const leaves = kind === 'zip' ? t`No zip was made.` : t`What was finished stays.`;
    return { title: t`Stopped`, message: leaves, tone: 'info' };
  }
  if (state === 'failed') {
    const title = bringsBack ? notUndone(kind) : nothingDone(kind);
    return { title, message: whyNot(job), tone: 'error' };
  }
  if (problemCount === 0) return { title: doneTitle(job, bringsBack) };
  return { title: leftOut(job, bringsBack), message: whyNot(job), tone: 'warning' };
}
