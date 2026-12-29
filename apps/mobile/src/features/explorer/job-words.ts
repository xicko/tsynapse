import { plural, t } from '@lingui/core/macro';
import type { showToast } from '@tsynapse/ui';

import { sentence } from '@/sentences/sentence';

import type { Job } from './provider';
import { partsOf } from './spot';

type Told = Parameters<typeof showToast>[0];

const ends: readonly Job['state'][] = ['done', 'failed', 'stopped'];

export const hasEnded = ({ state }: Job): boolean => ends.includes(state);

function doneTitle({ kind, itemCount }: Job, bringsBack: boolean): string {
  if (bringsBack) return plural(itemCount, { one: '# item is back', other: '# items are back' });
  return kind === 'trash'
    ? plural(itemCount, { one: '# item is in the trash', other: '# items are in the trash' })
    : plural(itemCount, { one: '# item deleted', other: '# items deleted' });
}

function whyNot({ problems }: Job): string | undefined {
  const [first] = problems;
  if (!first) return undefined;
  const name = partsOf(first.path).at(-1);
  const reason = sentence(first.reason);
  return name === undefined ? reason : `${name}: ${reason}`;
}

export function endOf(job: Job, bringsBack: boolean): Told | undefined {
  const { state, problemCount } = job;
  if (state === 'stopped') return undefined;
  if (state === 'failed') {
    const title = bringsBack ? t`Nothing was brought back` : t`Nothing was deleted`;
    return { title, message: whyNot(job), tone: 'error' };
  }
  if (problemCount === 0) return { title: doneTitle(job, bringsBack) };
  const title = plural(problemCount, {
    one: '# item stayed where it was',
    other: '# items stayed where they were',
  });
  return { title, message: whyNot(job), tone: 'warning' };
}
