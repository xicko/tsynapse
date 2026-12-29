import { t } from '@lingui/core/macro';
import type { File as HubFile } from '@tsynapse/api';
import { Copy, Download, Info, ListChecks, PanelsTopLeft, Trash2 } from '@tamagui/lucide-icons';
import { confirm, showToast, type MenuItem } from '@tsynapse/ui';

import { copyText } from '@/components/copy-text';
import { useStillShown } from '@/components/use-still-shown';
import { showFailure } from '@/hub/show-failure';
import { leaveShown } from '@/navigation/details/leave-shown';
import { hasDetails } from '@/navigation/layout-store';
import { openOnTab } from '@/navigation/places';
import { openSheet } from '@/sheets/open-sheet';

import { deletionQuestion } from './entry-text';
import { groupIdOf, nameOf, type StoredEntry } from './file-entries';
import { useDeleteFiles } from './file-removal';
import { useBrowserDownload } from './files-queries';
import { openFilePage } from './page/open-file-page';
import { fetchesHere } from './transfers/fetch-with-shell';
import { usePhoneDownload } from './transfers/use-phone-download';

export function openEntry(entryId: string): void {
  const groupId = groupIdOf(entryId);
  if (hasDetails()) openOnTab({ pathname: '/storage', params: { show: entryId } });
  else if (groupId === undefined) {
    void openSheet('file-sheet', { fileId: entryId });
  } else void openSheet('group-sheet', { groupId });
}

export const openFile = ({ id }: Pick<HubFile, 'id'>) => openEntry(id);

type After = {
  readonly onSuccess?: () => void;
  readonly saysProblem?: boolean;
};

export function useEntryRemoval(entry: StoredEntry) {
  const { mutateAsync, isPending, error } = useDeleteFiles();
  const shown = useStillShown();
  const askAndRemove = async ({ onSuccess, saysProblem = false }: After) => {
    const sure = await confirm({
      ...deletionQuestion([entry]),
      confirmLabel: t`Delete`,
      icon: 'delete',
      because: 'lost',
    });
    if (!sure) return;
    await mutateAsync([entry]).then(
      () => {
        if (shown.current) onSuccess?.();
        const title = 'group' in entry ? t`Files deleted` : t`File deleted`;
        showToast({ title, message: nameOf(entry) });
      },
      (problem: unknown) => {
        if (saysProblem && shown.current) return;
        showFailure(t`${{ name: nameOf(entry) }} was not deleted`, problem);
      },
    );
  };
  return { askAndRemove, isPending, error };
}

export function useDownloadWithBrowser(entry: StoredEntry) {
  const { mutateAsync, isPending, error } = useBrowserDownload();
  const shown = useStillShown();
  const download = ({ onSuccess, saysProblem = false }: After) =>
    mutateAsync(entry.id).then(
      () => {
        if (shown.current) onSuccess?.();
        showToast({
          title:
            'group' in entry
              ? t`Your browser downloads the files as a zip`
              : t`Your browser downloads the file`,
          message: nameOf(entry),
          tone: 'info',
        });
      },
      (problem: unknown) => {
        if (saysProblem && shown.current) return;
        showFailure(t`${{ name: nameOf(entry) }} was not downloaded`, problem);
      },
    );
  return { download, isPending, error };
}

export function useEntryMenu(
  entry: StoredEntry,
  onChoose: () => void,
  shown = false,
): readonly MenuItem[] {
  const phone = usePhoneDownload();
  const { download } = useDownloadWithBrowser(entry);
  const { askAndRemove } = useEntryRemoval(entry);
  const name = nameOf(entry);
  const fetchFiles = async () => {
    if (!fetchesHere()) return download({});
    await phone
      .mutateAsync([entry])
      .catch((error: unknown) => showFailure(t`${name} was not downloaded`, error));
  };
  const page: readonly MenuItem[] =
    'file' in entry && entry.file.isPage
      ? [
          {
            name: 'page',
            label: t`Open the page`,
            icon: PanelsTopLeft,
            run: () => void openFilePage(entry.id),
          },
        ]
      : [];
  return [
    ...page,
    { name: 'open', label: t`Details`, icon: Info, run: () => openEntry(entry.id) },
    { name: 'download', label: t`Download`, icon: Download, run: () => void fetchFiles() },
    {
      name: 'copy-name',
      label: t`Copy name`,
      icon: Copy,
      run: () => void copyText(name, t`Name`),
    },
    { name: 'choose', label: t`Select`, icon: ListChecks, run: onChoose },
    {
      name: 'delete',
      label: t`Delete`,
      icon: Trash2,
      danger: true,
      run: () => void askAndRemove(shown ? { onSuccess: leaveShown() } : {}),
    },
  ];
}
