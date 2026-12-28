import { t } from '@lingui/core/macro';

import { confirm } from '../components/confirm';
import { useTypedInside } from '../components/typed-texts';

const askToDiscard = () =>
  confirm({
    title: t`Discard what you typed?`,
    message: t`It was not saved.`,
    confirmLabel: t`Discard`,
    icon: 'delete',
    because: 'lost',
  });

export function useLeaving(onClose: () => void) {
  const { holdsTyped, inside } = useTypedInside();
  const leave = async (): Promise<boolean> => {
    const leaves = !holdsTyped || (await askToDiscard());
    if (leaves) onClose();
    return leaves;
  };
  return { holdsTyped, inside, leave };
}
