import { Download, Trash2 } from '@tamagui/lucide-icons';
import { Button, Problem } from '@tsynapse/ui';

import { problemOf } from '@/hub/failure';

import type { StoredEntry } from './file-entries';
import { useDownloadWithBrowser, useEntryRemoval } from './use-entry-menu';

export type DetailsActions = {
  readonly onStarted: () => void;
  readonly onDelete: () => () => void;
};

type BrowserDownloadProps = Pick<DetailsActions, 'onStarted'> & { readonly entry: StoredEntry };

export function BrowserDownload({ entry, onStarted }: BrowserDownloadProps) {
  const { download, isPending, error } = useDownloadWithBrowser(entry);
  return (
    <>
      <Button
        justify="flex-start"
        look={'file' in entry && entry.file.isPage ? 'outline' : 'primary'}
        icon={Download}
        busy={isPending}
        onPress={() => void download({ onSuccess: onStarted, saysProblem: true })}
      >
        {'group' in entry ? 'Download as a zip' : 'Download'}
      </Button>
      <Problem>{problemOf(error)}</Problem>
    </>
  );
}

type DeleteButtonProps = Pick<DetailsActions, 'onDelete'> & { readonly entry: StoredEntry };

export function DeleteButton({ entry, onDelete }: DeleteButtonProps) {
  const { askAndRemove, isPending, error } = useEntryRemoval(entry);
  return (
    <>
      <Button
        justify="flex-start"
        icon={Trash2}
        busy={isPending}
        onPress={() => void askAndRemove({ onSuccess: onDelete(), saysProblem: true })}
      >
        Delete
      </Button>
      <Problem>{problemOf(error)}</Problem>
    </>
  );
}
