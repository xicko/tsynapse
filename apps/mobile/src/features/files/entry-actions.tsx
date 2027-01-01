import { t } from '@lingui/core/macro';
import { Download, Trash2 } from '@tamagui/lucide-icons';
import { Problem } from '@tsynapse/ui';

import { WideButton } from '@/components/wide-button';
import { problemOf } from '@/hub/failure';
import { useHasDetails } from '@/navigation/layout-store';

import type { StoredEntry } from './file-entries';
import { useDownloadWithBrowser, useEntryRemoval } from './use-entry-menu';

export type DetailsActions = {
  readonly onStarted: () => void;
  readonly onDelete: () => () => void;
};

type BrowserDownloadProps = Pick<DetailsActions, 'onStarted'> & { readonly entry: StoredEntry };

export function BrowserDownload({ entry, onStarted }: BrowserDownloadProps) {
  const isBeside = useHasDetails();
  const { download, isPending, error } = useDownloadWithBrowser(entry);
  return (
    <>
      <WideButton
        look={isBeside || ('file' in entry && entry.file.isPage) ? 'outline' : 'primary'}
        icon={Download}
        busy={isPending}
        onPress={() => void download({ onSuccess: onStarted, saysProblem: true })}
      >
        {'group' in entry ? t`Download as a zip` : t`Download`}
      </WideButton>
      <Problem>{problemOf(error)}</Problem>
    </>
  );
}

type DeleteButtonProps = Pick<DetailsActions, 'onDelete'> & { readonly entry: StoredEntry };

export function DeleteButton({ entry, onDelete }: DeleteButtonProps) {
  const { askAndRemove, isPending, error } = useEntryRemoval(entry);
  return (
    <>
      <WideButton
        look="outline"
        icon={Trash2}
        busy={isPending}
        onPress={() => void askAndRemove({ onSuccess: onDelete(), saysProblem: true })}
      >
        {t`Delete`}
      </WideButton>
      <Problem>{problemOf(error)}</Problem>
    </>
  );
}
