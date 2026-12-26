import { ExternalLink, FolderDown, Share2, X } from '@tamagui/lucide-icons';
import { confirm, showToast, type MenuItem } from '@tsynapse/ui';

import { countOf } from '../entry-text';
import { downloadStore } from '../on-device/downloads';
import { isSaved, type DownloadRecord, type Transfer } from '../transfers/transfer';
import {
  openDownload,
  saveDownload,
  shareDownload,
  type Action,
} from '../transfers/download-deeds';
import { useTransferEngine } from '../transfers/use-transfers';

export type Arrived = Transfer & { readonly record: DownloadRecord };

async function run(action: Action, { record }: Arrived): Promise<void> {
  const outcome = await action(record);
  if (!outcome) return;
  showToast({
    title: outcome.text,
    message: record.name,
    ...(outcome.failed ? { tone: 'error' } : {}),
  });
}

function removalQuestion(kept: readonly Arrived[]) {
  const [first] = kept;
  const what = kept.length === 1 && first ? `"${first.record.name}"` : countOf(kept.length);
  return {
    title: kept.length === 1 ? 'Remove this file?' : `Remove ${countOf(kept.length)}?`,
    message: `This deletes the copy of ${what} that the app keeps on this device.`,
    confirmLabel: 'Remove',
  };
}

export function useArrivedActions() {
  const engine = useTransferEngine();

  const clear = async (arrived: readonly Arrived[]) => {
    const kept = arrived.filter((transfer) => !isSaved(transfer));
    if (kept.length > 0 && !(await confirm(removalQuestion(kept)))) return;
    await engine.cancel(...arrived.map(({ record }) => record.id));
  };

  const openFirst = (arrived: Arrived) =>
    void run(isSaved(arrived) ? openDownload : shareDownload, arrived);

  const menuOf = (arrived: Arrived): readonly MenuItem[] => {
    const saved = isSaved(arrived);
    const openItem = { name: 'open', label: 'Open', icon: ExternalLink };
    const saveLabel = saved ? 'Save somewhere else' : 'Save to a folder';
    const saveItem = { name: 'save', label: saveLabel, icon: FolderDown };
    return [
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
