import type { File as HubFile } from '@tsynapse/api';
import { Download, Trash2 } from '@tamagui/lucide-icons';
import { confirm, showToast, type MenuItem } from '@tsynapse/ui';

import { failureMessage } from '@/hub/failure';
import { showFailure } from '@/hub/show-failure';
import { useSelection, type Selection } from '@/selection/use-selection';

import { useBrowserDownload, useDeleteFile } from './files-queries';
import { downloadStore } from './on-device/downloads';
import { useTransferEngine } from './transfers/use-transfers';

const betweenDownloads = 400;

const pause = () => new Promise<void>((resolve) => setTimeout(resolve, betweenDownloads));

const countOf = (count: number) => (count === 1 ? '1 file' : `${count} files`);

function question(files: readonly HubFile[]) {
  const [first] = files;
  return files.length === 1 && first
    ? {
        title: 'Delete this file?',
        message: `"${first.name}" is deleted from the hub for every device.`,
      }
    : {
        title: `Delete ${countOf(files.length)}?`,
        message: 'They are deleted from the hub for every device.',
      };
}

type Failed = { readonly name: string; readonly reason: unknown };

function report(count: number, failed: readonly Failed[]): void {
  const [first] = failed;
  if (!first) {
    showToast({ title: `${countOf(count)} deleted` });
    return;
  }
  const others = failed.length === 1 ? '' : ` and ${failed.length - 1} more`;
  showToast({
    title: `${failed.length} of ${countOf(count)} not deleted`,
    message: `${first.name}${others}: ${failureMessage(first.reason)}`,
    tone: 'error',
  });
}

export type ChosenFiles = {
  readonly selection: Selection;
  readonly actions: readonly MenuItem[];
};

export function useChosenFiles(
  files: readonly HubFile[] | undefined = [],
  shown: string | undefined,
): ChosenFiles {
  const engine = useTransferEngine();
  const browser = useBrowserDownload();
  const removal = useDeleteFile();
  const selection = useSelection(
    files.map(({ id }) => [id]),
    shown,
  );
  const chosen = files.filter(({ id }) => selection.ids.includes(id));

  const downloadWithBrowser = async () => {
    for (const { id, name } of chosen) {
      try {
        await browser.mutateAsync(id);
      } catch (error) {
        showFailure(`${name} was not downloaded`, error);
      }
      await pause();
    }
  };
  const download = () => {
    selection.clear();
    if (!downloadStore) void downloadWithBrowser();
    else for (const file of chosen) engine.download(file);
  };
  const remove = async () => {
    const sure = await confirm({ ...question(chosen), confirmLabel: 'Delete', destroys: true });
    if (!sure) return;
    selection.clear();
    const results = await Promise.allSettled(chosen.map(({ id }) => removal.mutateAsync(id)));
    const failed = chosen.flatMap(({ name }, index) => {
      const result = results[index];
      return result?.status === 'rejected' ? [{ name, reason: result.reason as unknown }] : [];
    });
    report(chosen.length, failed);
  };

  return {
    selection,
    actions: [
      { name: 'download', label: 'Download', icon: Download, run: download },
      { name: 'delete', label: 'Delete', icon: Trash2, danger: true, run: () => void remove() },
    ],
  };
}
