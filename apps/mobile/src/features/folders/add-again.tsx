import { t } from '@lingui/core/macro';
import type { Folder, FolderComputer } from '@tsynapse/api';
import { Button, confirm } from '@tsynapse/ui';

import { useAddAgain } from './folder-queries';

type AddAgainProps = {
  readonly folder: Folder;
  readonly computer: FolderComputer;
  readonly name: string;
};

export function AddAgain({ folder, computer, name }: AddAgainProps) {
  const { mutate, isPending } = useAddAgain(folder, computer);
  const ask = async () => {
    const agreed = await confirm({
      title: t`Add ${name} to ${{ folder: folder.name }} again?`,
      message: t`${name} gets the files of the other computers. Files that are already at ${{ path: computer.path }} there are sent to the others, too. Nothing is deleted.`,
      confirmLabel: t`Add again`,
      icon: 'syncFolders',
      because: 'outside',
    });
    if (agreed) mutate();
  };
  return (
    <Button
      look="outline"
      self="flex-start"
      mt="$2"
      aria-label={t`Add ${name} to ${{ folder: folder.name }} again`}
      busy={isPending}
      onPress={() => void ask()}
    >{t`Add again`}</Button>
  );
}
