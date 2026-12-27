import type { SavedArtifact } from '@tsynapse/api';
import type { showToast } from '@tsynapse/ui';

import { failureMessage } from '@/hub/failure';

type Words = Pick<Parameters<typeof showToast>[0], 'title' | 'message' | 'tone'>;

export type SaveOutcome = {
  readonly saved: readonly SavedArtifact[];
  readonly problems: readonly unknown[];
};

const olderVersion =
  'This is the version on the hub. The file on its computer may have changed since.';

const notCompared =
  'Name and size are the same. The content could not be compared, so it may be another version.';

const newerVersion = 'It changed since the agent sent it, so this is the newer version.';

const single = {
  saved: ({ name, kept }: SavedArtifact): Words =>
    kept
      ? { title: 'Saved to Files', message: `${name}. ${olderVersion}`, tone: 'warning' }
      : { title: 'Saved to Files', message: name },
  existing: ({ name, kept }: SavedArtifact): Words =>
    kept
      ? { title: 'It is in Files already', message: `${name}. ${notCompared}`, tone: 'warning' }
      : { title: 'It is in Files already', message: name, tone: 'info' },
  coming: ({ name, changed }: SavedArtifact): Words => ({
    title: 'On its way to Files',
    message: `${name} comes from its computer.${changed ? ` ${newerVersion}` : ''}`,
    tone: 'info',
  }),
};

export function wordsFor({ saved, problems }: SaveOutcome): Words {
  const [first] = saved;
  if (problems.length > 0) {
    const reason = failureMessage(problems[0]);
    if (!first) {
      const title = problems.length === 1 ? 'Not saved to Files' : 'Nothing was saved to Files';
      return { title, message: reason, tone: 'error' };
    }
    const title = `${problems.length} of ${saved.length + problems.length} not saved to Files`;
    return { title, message: reason, tone: 'error' };
  }
  if (first && saved.length === 1) return single[first.state](first);
  const count = (state: SavedArtifact['state']) =>
    saved.filter((one) => one.state === state).length;
  const [there, coming] = [count('existing'), count('coming')];
  const ready = saved.length - coming;
  if (ready === 0) return { title: `${coming} are on their way to Files`, tone: 'info' };
  const more = [
    ...(there > 0 ? [`${there} ${there === 1 ? 'was' : 'were'} there already.`] : []),
    ...(coming > 0 ? [`${coming} more ${coming === 1 ? 'is' : 'are'} on the way.`] : []),
  ];
  const title = `${ready} ${ready === 1 ? 'is' : 'are'} in Files`;
  return { title, message: more.join(' ') || undefined };
}
