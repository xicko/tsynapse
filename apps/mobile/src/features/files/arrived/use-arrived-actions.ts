import { ExternalLink, FolderDown, PanelsTopLeft, Share2, X } from '@tamagui/lucide-icons';
import { confirm, type MenuItem } from '@tsynapse/ui';

import { countOf } from '../entry-text';
import { downloadStore } from '../on-device/downloads';
import { mayBePage, openReceivedPage } from '../page/copy-on-phone';
import { openDownload, saveDownload, shareDownload } from '../transfers/download-deeds';
import { isSaved } from '../transfers/transfer';
import { useTransferEngine } from '../transfers/use-transfers';
import { openKept, run, type Arrived } from './open-kept';

function removalQuestion(kept: readonly Arrived[]) {
  const [first] = kept;
  const what = kept.length === 1 && first ? `"${first.record.name}"` : countOf(kept.length);
  return {
    title: kept.length === 1 ? 'Remove this file?' : `Remove ${countOf(kept.length)}?`,
    message: `This deletes the copy of ${what} that the app keeps on this device.`,
    confirmLabel: 'Remove',
    icon: 'delete',
    destroys: true,
  } as const;
}

export function useArrivedActions() {
  const engine = useTransferEngine();

  const clear = async (arrived: readonly Arrived[]) => {
    const kept = arrived.filter((transfer) => !isSaved(transfer));
    if (kept.length > 0 && !(await confirm(removalQuestion(kept)))) return;
    await engine.cancel(...arrived.map(({ record }) => record.id));
  };

  const openFirst = (arrived: Arrived) =>
    void (mayBePage(arrived.record) ? openReceivedPage(arrived.record.fileId) : openKept(arrived));

  const menuOf = (arrived: Arrived): readonly MenuItem[] => {
    const saved = isSaved(arrived);
    const isPage = mayBePage(arrived.record);
    const openLabel = isPage ? 'Open in another app' : 'Open';
    const openItem = { name: 'open', label: openLabel, icon: ExternalLink };
    const pageItem = { name: 'page', label: 'Open the page', icon: PanelsTopLeft };
    const saveLabel = saved ? 'Save somewhere else' : 'Save to a folder';
    const saveItem = { name: 'save', label: saveLabel, icon: FolderDown };
    return [
      ...(isPage ? [{ ...pageItem, run: () => void openReceivedPage(arrived.record.fileId) }] : []),
      ...(saved ? [{ ...openItem, run: () => void run(openDownload, arrived) }] : []),
      {
        name: 'share',
        label: saved ? 'Share' : 'Open or share',
        icon: Share2,
        run: () => void run(shareDownload, arrived),
      },
      ...(downloadStore?.saveToFolder
        ? [{ ...saveItem, run: () => void run(saveDownload, arrived) }]
        : []),
      {
        name: 'remove',
        label: 'Remove from this list',
        icon: X,
        run: () => void clear([arrived]),
      },
    ];
  };

  return { clear, openFirst, menuOf };
}
