import { plural, t } from '@lingui/core/macro';
import { confirm } from '@tsynapse/ui';

import type { ChosenEntries, Place } from './provider';
import { useStartJob } from './use-start-job';

export type ChosenOnes = {
  readonly wanted: ChosenEntries;
  readonly count: number;
  readonly name: string | undefined;
};

const question = ({ count, name }: ChosenOnes, hasTrash: boolean) => ({
  title:
    name === undefined
      ? plural(count, { one: 'Delete # item?', other: 'Delete # items?' })
      : t`Delete “${name}”?`,
  message: hasTrash
    ? t`This cannot be undone.`
    : t`This place has no trash, so this cannot be undone.`,
  confirmLabel: t`Delete`,
  icon: 'delete' as const,
  because: 'lost' as const,
});

export function useRemoval(deviceId: string, place: Place) {
  const start = useStartJob(deviceId);
  const isTrash = place.kind === 'trash';
  const goesToTrash = place.can.includes('trash') && !isTrash;

  const remove = async (chosen: ChosenOnes): Promise<boolean> => {
    if (!goesToTrash && !(await confirm(question(chosen, isTrash)))) return false;
    return start({ kind: goesToTrash ? 'trash' : 'delete', ...chosen.wanted });
  };
  return { goesToTrash, remove };
}
