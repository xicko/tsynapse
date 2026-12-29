import { plural, t } from '@lingui/core/macro';
import { Download, Trash2 } from '@tamagui/lucide-icons';
import { confirm, showToast, type MenuItem } from '@tsynapse/ui';

import { showFailure } from '@/hub/show-failure';
import { useSelection, type Selection } from '@/selection/use-selection';

import { deletionQuestion, filesIn } from './entry-text';
import { nameOf, type StoredEntry } from './file-entries';
import { useDeleteFiles } from './file-removal';
import { useBrowserDownload } from './files-queries';
import { fetchesHere } from './transfers/fetch-with-shell';
import { usePhoneDownload } from './transfers/use-phone-download';

const betweenDownloads = 400;

const pause = () => new Promise<void>((resolve) => setTimeout(resolve, betweenDownloads));

export type ChosenEntries = {
  readonly selection: Selection;
  readonly actions: readonly MenuItem[];
};

export function useChosenEntries(
  entries: readonly StoredEntry[] | undefined = [],
  shown: string | undefined,
): ChosenEntries {
  const phone = usePhoneDownload();
  const browser = useBrowserDownload();
  const removal = useDeleteFiles();
  const selection = useSelection(
    entries.map(({ id }) => [id]),
    shown,
  );
  const ids = new Set(selection.ids);
  const chosen = entries.filter(({ id }) => ids.has(id));

  const downloadWithBrowser = async () => {
    for (const entry of chosen) {
      try {
        await browser.mutateAsync(entry.id);
      } catch (error) {
        showFailure(t`${{ name: nameOf(entry) }} was not downloaded`, error);
      }
      await pause();
    }
  };
  const download = () => {
    selection.clear();
    if (!fetchesHere()) {
      void downloadWithBrowser();
      return;
    }
    void phone
      .mutateAsync(chosen)
      .catch((error: unknown) => showFailure(t`Not all files are downloaded`, error));
  };
  const remove = async () => {
    const sure = await confirm({
      ...deletionQuestion(chosen),
      confirmLabel: t`Delete`,
      icon: 'delete',
      because: 'lost',
    });
    if (!sure) return;
    selection.clear();
    const count = filesIn(chosen);
    await removal.mutateAsync(chosen).then(
      () =>
        showToast({
          title: plural(count, { one: '# file deleted', other: '# files deleted' }),
        }),
      (error: unknown) =>
        showFailure(
          plural(count, { one: '# file not deleted', other: '# files not deleted' }),
          error,
        ),
    );
  };

  return {
    selection,
    actions: [
      { name: 'download', label: t`Download`, icon: Download, run: download },
      { name: 'delete', label: t`Delete`, icon: Trash2, danger: true, run: () => void remove() },
    ],
  };
}
