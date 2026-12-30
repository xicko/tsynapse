import type { Folder } from '@tsynapse/api';

export type FolderOffer = {
  readonly folder: Folder;
  readonly path: string | undefined;
  readonly shown: string;
};

export function foldersFor(
  folders: readonly Folder[],
  source: string,
  target: string,
): readonly FolderOffer[] {
  return folders.flatMap((folder) => {
    const own = folder.computers.find(({ nodeId }) => nodeId === source);
    const isThere = folder.computers.some(({ nodeId }) => nodeId === target);
    if (!own || isThere) return [];
    const path = own.path.startsWith('~') ? own.path : undefined;
    return [{ folder, path, shown: path ?? `~/Synced/${folder.name}` }];
  });
}
