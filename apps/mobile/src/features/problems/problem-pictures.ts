import type { PictureName } from '@tsynapse/ui';

const pictures: Readonly<Record<string, PictureName>> = {
  'agent-messages': 'agents',
  backup: 'backup',
  'backup-copies': 'copyElsewhere',
  'computer-disk': 'disk',
  'computer-gone': 'computer',
  'computer-heat': 'heat',
  disk: 'hub',
  'files-folder': 'folder',
  'folders-apart': 'syncFolders',
  key: 'expires',
  'node-link': 'disconnect',
  push: 'push',
  restarts: 'restart',
  'silent-phone': 'phone',
  tailnet: 'notConnected',
};

export const pictureOf = (kind: string): PictureName => pictures[kind] ?? 'problem';
