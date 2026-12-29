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
    case 'measure':
    case 'zip':
    case 'unzip':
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
  if (kind === 'copy') return t`Nothing was copied`;
  return kind === 'move' ? t`Nothing was moved` : t`Nothing was deleted`;
}

function doneTitle({ kind, itemCount }: Job, bringsBack: boolean): string {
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
    case 'delete':
    case 'measure':
    case 'zip':
    case 'unzip':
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

const leftOut = ({ kind, problemCount }: Job): string =>
  kind === 'copy'
    ? plural(problemCount, { one: '# item was not copied', other: '# items were not copied' })
    : plural(problemCount, {
        one: '# item stayed where it was',
        other: '# items stayed where they were',
      });

export function endOf(job: Job, bringsBack: boolean): Told {
  const { state, kind, problemCount } = job;
  if (state === 'stopped') {
    return { title: t`Stopped`, message: t`What was finished stays.`, tone: 'info' };
  }
  if (state === 'failed') {
    const title = bringsBack ? t`Nothing was brought back` : nothingDone(kind);
    return { title, message: whyNot(job), tone: 'error' };
  }
  if (problemCount === 0) return { title: doneTitle(job, bringsBack) };
  return { title: leftOut(job), message: whyNot(job), tone: 'warning' };
}
