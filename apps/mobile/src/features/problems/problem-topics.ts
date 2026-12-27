import type { PictureName } from '@tsynapse/ui';

type Topic = { readonly title: string; readonly icon: PictureName };

const topics: Readonly<Record<string, Topic>> = {
  'agent-messages': { title: 'Unknown messages', icon: 'agents' },
  backup: { title: 'Backups', icon: 'backup' },
  'backup-copies': { title: 'Copies of backups', icon: 'copyElsewhere' },
  'computer-disk': { title: 'Disk of a computer', icon: 'disk' },
  'computer-gone': { title: 'Missing computers', icon: 'computer' },
  'computer-heat': { title: 'Heat', icon: 'heat' },
  disk: { title: 'Disk of the hub', icon: 'hub' },
  'files-folder': { title: 'Files of the hub', icon: 'folder' },
  'folders-apart': { title: 'Synced folders', icon: 'syncFolders' },
  key: { title: 'Tailscale keys', icon: 'expires' },
  'node-link': { title: 'tsynapse is off', icon: 'disconnect' },
  'not-back': { title: 'After a restart', icon: 'restart' },
  'place-offline': { title: 'Places offline', icon: 'place' },
  push: { title: 'Push messages', icon: 'push' },
  restarts: { title: 'Stops of the hub', icon: 'stop' },
  'silent-phone': { title: 'Stopped phone apps', icon: 'phone' },
  tailnet: { title: 'Tailnet', icon: 'notConnected' },
};

export function topicOf(kind: string, label: string) {
  const topic = topics[kind];
  return topic
    ? { ...topic, hint: label }
    : { title: label, icon: 'problem' as const, hint: undefined };
}
