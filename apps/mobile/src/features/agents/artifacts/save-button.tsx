import { IconButton } from '@tsynapse/ui';
import type { ComponentProps } from 'react';

import { saveToFiles, useSaveToFiles } from './save-to-files';

type SaveButtonProps = Pick<ComponentProps<typeof IconButton>, 'look'> & {
  readonly contentId: string;
  readonly onLeave?: () => void;
};

export function SaveButton({ contentId, onLeave, ...looks }: SaveButtonProps) {
  const { save, isPending } = useSaveToFiles();
  return (
    <IconButton
      {...looks}
      {...saveToFiles}
      busy={isPending}
      onPress={() => void save([{ contentId }], onLeave)}
    />
  );
}
