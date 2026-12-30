import { plural, t } from '@lingui/core/macro';
import type { Folder, Node } from '@tsynapse/api';

import { useFolders, useSaveFolder } from '@/features/folders/folder-queries';
import { showFailure } from '@/hub/show-failure';
import { useTellMissing } from '@/queries/missing-parts';

import { foldersFor } from './folder-plan';
import { TakeOver } from './take-over';

type FolderOffersProps = { readonly node: Node; readonly source: string };

export function FolderOffers({ node, source }: FolderOffersProps) {
  const query = useFolders();
  useTellMissing(query, t`synced folders`);
  const folders = query.data ?? [];
  const { mutateAsync, isPending } = useSaveFolder();
  const offers = foldersFor(folders, source, node.id);
  const add = async ({ id, name, computers }: Folder, path: string | undefined) => {
    const held = computers.map((computer) => ({ nodeId: computer.nodeId, path: computer.path }));
    const place = path === undefined ? { nodeId: node.id } : { nodeId: node.id, path };
    try {
      await mutateAsync({ folderId: id, body: { name, computers: [...held, place] } });
    } catch (error) {
      showFailure(t`Could not add ${name}`, error);
    }
  };
  const addAll = async (keys: readonly string[]) => {
    for (const { folder, path } of offers.filter((offer) => keys.includes(offer.folder.id))) {
      await add(folder, path);
    }
  };
  return (
    <TakeOver
      label={t`Synced folders`}
      rows={offers.map(({ folder, shown }) => ({
        key: folder.id,
        label: folder.name,
        explanation: shown,
      }))}
      take={(count) =>
        plural(count, { 0: 'Nothing is chosen', one: 'Sync # folder', other: 'Sync # folders' })
      }
      busy={isPending}
      onTake={(keys) => void addAll(keys)}
    />
  );
}
