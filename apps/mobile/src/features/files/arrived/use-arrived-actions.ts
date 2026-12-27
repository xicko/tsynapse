import { plural, t } from '@lingui/core/macro';
import { ExternalLink, FolderDown, PanelsTopLeft, Share2, X } from '@tamagui/lucide-icons';
import { confirm, type MenuItem } from '@tsynapse/ui';

import { downloadStore } from '../on-device/downloads';
import { mayBePage, openReceivedPage } from '../page/copy-on-phone';
import { openDownload, saveDownload, shareDownload } from '../transfers/download-deeds';
import { isSaved } from '../transfers/transfer';
import { useTransferEngine } from '../transfers/use-transfers';
import { openKept, run, type Arrived } from './open-kept';

function removalQuestion(kept: readonly Arrived[]) {
  const [first] = kept;
  const name = first?.record.name ?? '';
  return {
    title: plural(
      { count: kept.length },
      { 1: 'Remove this file?', one: 'Remove # file?', other: 'Remove # files?' },
    ),
    message: plural(
      { count: kept.length },
      {
        1: `This deletes the copy of "${name}" that the app keeps on this device.`,
        one: 'This deletes the copy of # file that the app keeps on this device.',
        other: 'This deletes the copies of # files that the app keeps on this device.',
      },
    ),
    confirmLabel: t`Remove`,
    icon: 'delete',
    because: 'lost',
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
    const openLabel = isPage ? t`Open in another app` : t`Open`;
    const openItem = { name: 'open', label: openLabel, icon: ExternalLink };
    const pageItem = { name: 'page', label: t`Open the page`, icon: PanelsTopLeft };
    const saveLabel = saved ? t`Save somewhere else` : t`Save to a folder`;
    const saveItem = { name: 'save', label: saveLabel, icon: FolderDown };
    return [
      ...(isPage ? [{ ...pageItem, run: () => void openReceivedPage(arrived.record.fileId) }] : []),
      ...(saved ? [{ ...openItem, run: () => void run(openDownload, arrived) }] : []),
      {
        name: 'share',
        label: saved ? t`Share` : t`Open or share`,
        icon: Share2,
        run: () => void run(shareDownload, arrived),
      },
      ...(downloadStore?.saveToFolder
        ? [{ ...saveItem, run: () => void run(saveDownload, arrived) }]
        : []),
      {
        name: 'remove',
        label: t`Remove from this list`,
        icon: X,
        run: () => void clear([arrived]),
      },
    ];
  };

  return { clear, openFirst, menuOf };
}
