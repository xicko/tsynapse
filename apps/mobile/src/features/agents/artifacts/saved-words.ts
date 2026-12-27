import { plural, t } from '@lingui/core/macro';
import type { SavedArtifact } from '@tsynapse/api';
import type { showToast } from '@tsynapse/ui';

import { failureMessage } from '@/hub/failure';

type Words = Pick<Parameters<typeof showToast>[0], 'title' | 'message' | 'tone'>;

export type SaveOutcome = {
  readonly saved: readonly SavedArtifact[];
  readonly problems: readonly unknown[];
};

const olderVersion = t`This is the version on the hub. The file on its computer may have changed since.`;

const notCompared = t`Name and size are the same. The content could not be compared, so it may be another version.`;

const newerVersion = t`It changed since the agent sent it, so this is the newer version.`;

const single = {
  saved: ({ name, kept }: SavedArtifact): Words =>
    kept
      ? { title: t`Saved to Files`, message: `${name}. ${olderVersion}`, tone: 'warning' }
      : { title: t`Saved to Files`, message: name },
  existing: ({ name, kept }: SavedArtifact): Words =>
    kept
      ? { title: t`It is in Files already`, message: `${name}. ${notCompared}`, tone: 'warning' }
      : { title: t`It is in Files already`, message: name, tone: 'info' },
  coming: ({ name, changed }: SavedArtifact): Words => ({
    title: t`On its way to Files`,
    message: [t`${name} comes from its computer.`, changed && newerVersion]
      .filter(Boolean)
      .join(' '),
    tone: 'info',
  }),
};

export function wordsFor({ saved, problems }: SaveOutcome): Words {
  const [first] = saved;
  if (problems.length > 0) {
    const reason = failureMessage(problems[0]);
    if (!first) {
      const title = plural(problems.length, {
        one: 'Not saved to Files',
        other: 'Nothing was saved to Files',
      });
      return { title, message: reason, tone: 'error' };
    }
    const [failed, all] = [problems.length, saved.length + problems.length];
    const title = t`${failed} of ${all} not saved to Files`;
    return { title, message: reason, tone: 'error' };
  }
  if (first && saved.length === 1) return single[first.state](first);
  const count = (state: SavedArtifact['state']) =>
    saved.filter((one) => one.state === state).length;
  const [there, coming] = [count('existing'), count('coming')];
  const ready = saved.length - coming;
  if (ready === 0) {
    const title = plural(coming, {
      one: '# is on its way to Files',
      other: '# are on their way to Files',
    });
    return { title, tone: 'info' };
  }
  const more = [
    there > 0 && plural(there, { one: '# was there already.', other: '# were there already.' }),
    coming > 0 && plural(coming, { one: '# more is on the way.', other: '# more are on the way.' }),
  ];
  const title = plural(ready, { one: '# is in Files', other: '# are in Files' });
  return { title, message: more.filter(Boolean).join(' ') || undefined };
}
