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
      title: `Add ${name} to ${folder.name} again?`,
      message: `${name} gets the files of the other computers. Files that lie at ${computer.path} there go to the others, too. Nothing is deleted.`,
      confirmLabel: 'Add again',
      icon: 'syncFolders',
    });
    if (agreed) mutate();
  };
  return (
    <Button
      look="outline"
      self="flex-start"
      mt="$2"
      aria-label={`Add ${name} to ${folder.name} again`}
      busy={isPending}
      onPress={() => void ask()}
    >
      Add again
    </Button>
  );
}
