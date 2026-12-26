import { Download, Trash2 } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';

import { Failure } from './fact';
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
        onPress={() => download({ onSuccess: onStarted })}
      >
        {'group' in entry ? 'Download as a zip' : 'Download'}
      </Button>
      <Failure error={error} />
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
        onPress={() => void askAndRemove({ onSuccess: onDelete() })}
      >
        {isPending ? 'Deleting…' : 'Delete'}
      </Button>
      <Failure error={error} />
    </>
  );
}
