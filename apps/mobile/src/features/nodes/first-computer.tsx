import { t } from '@lingui/core/macro';
import { Plus } from '@tamagui/lucide-icons';
import { Button, EmptyState } from '@tsynapse/ui';

import { openSheet } from '@/sheets/open-sheet';

export function AddComputerButton() {
  return (
    <Button
      look="primary"
      shrink={0}
      icon={Plus}
      onPress={() => void openSheet('add-computer-sheet')}
    >{t`Add a computer`}</Button>
  );
}

type FirstComputerProps = { readonly title?: string; readonly message: string };

export function FirstComputer({ title = t`No computers yet`, message }: FirstComputerProps) {
  return (
    <EmptyState title={title} message={message}>
      <AddComputerButton />
    </EmptyState>
  );
}
