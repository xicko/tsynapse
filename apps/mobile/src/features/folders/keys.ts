import type { FolderPlace } from '@tsynapse/api';

export const folderKeys = {
  list: ['folders'],
  states: ['folder-states'],
  check: (name: string, computers: readonly FolderPlace[]) => ['folder-checks', name, computers],
  save: ['folders', 'save'],
  addAgain: (folderId: string, nodeId: string) => ['folders', 'add-again', folderId, nodeId],
  remove: (folderId: string) => ['folders', 'remove', folderId],
} as const;
