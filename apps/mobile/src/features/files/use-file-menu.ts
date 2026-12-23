import type { File as HubFile } from '@tsynapse/api';
import { Copy, Download, Info, ListChecks, Trash2 } from '@tamagui/lucide-icons';
import { confirm, showToast, type MenuItem } from '@tsynapse/ui';
import { SheetManager } from 'react-native-actions-sheet';

import { copyText } from '@/components/copy-text';
import { showFailure } from '@/hub/show-failure';
import { leaveShown } from '@/navigation/details/leave-shown';
import { hasDetails } from '@/navigation/layout-store';
import { openOnTab } from '@/navigation/places';

import { useBrowserDownload, useDeleteFile } from './files-queries';
import { downloadStore } from './on-device/downloads';
import { useTransferEngine } from './transfers/use-transfers';

type NamedFile = Pick<HubFile, 'id' | 'name'>;

export function openFile({ id }: Pick<HubFile, 'id'>): void {
  if (hasDetails()) openOnTab({ pathname: '/storage', params: { show: id } });
  else void SheetManager.show('file-sheet', { payload: { fileId: id } });
}

type After = {
  readonly onSuccess?: () => void;
  readonly onError?: (error: unknown) => void;
};

export function useFileRemoval({ id, name }: NamedFile) {
  const { mutate, isPending, error } = useDeleteFile();
  const askAndRemove = async (after: After) => {
    const sure = await confirm({
      title: 'Delete this file?',
      message: `"${name}" is deleted from the hub for every device.`,
      confirmLabel: 'Delete',
      destroys: true,
    });
    if (!sure) return;
    mutate(id, {
      onSuccess: () => {
        after.onSuccess?.();
        showToast({ title: 'File deleted', message: name });
      },
      onError: after.onError,
    });
  };
  return { askAndRemove, isPending, error };
}

export function useDownloadWithBrowser({ id, name }: NamedFile) {
  const { mutate, isPending, error } = useBrowserDownload();
  const download = (after: After) =>
    mutate(id, {
      onSuccess: () => {
        after.onSuccess?.();
        showToast({ title: 'Your browser downloads the file', message: name });
      },
      onError: after.onError,
    });
  return { download, isPending, error };
}

export function useFileMenu(
  file: HubFile,
  onChoose: () => void,
  shown = false,
): readonly MenuItem[] {
  const engine = useTransferEngine();
  const { download } = useDownloadWithBrowser(file);
  const { askAndRemove } = useFileRemoval(file);
  const fetchFile = () => {
    if (downloadStore) engine.download(file);
    else download({ onError: (error) => showFailure(`${file.name} was not downloaded`, error) });
  };
  return [
    { name: 'open', label: 'Details', icon: Info, run: () => openFile(file) },
    { name: 'download', label: 'Download', icon: Download, run: fetchFile },
    {
      name: 'copy-name',
      label: 'Copy name',
      icon: Copy,
      run: () => void copyText(file.name, 'Name'),
    },
    { name: 'choose', label: 'Select', icon: ListChecks, run: onChoose },
    {
      name: 'delete',
      label: 'Delete',
      icon: Trash2,
      danger: true,
      run: () =>
        void askAndRemove({
          ...(shown ? { onSuccess: leaveShown() } : {}),
          onError: (error) => showFailure(`${file.name} was not deleted`, error),
        }),
    },
  ];
}
