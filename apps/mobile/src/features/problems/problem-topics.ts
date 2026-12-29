import { t } from '@lingui/core/macro';
import type { PictureName } from '@tsynapse/ui';

type Topic = { readonly title: string; readonly icon: PictureName };

const topics: Readonly<Record<string, Topic>> = {
  'agent-messages': { title: t`Unknown messages`, icon: 'agents' },
  backup: { title: t`Backups`, icon: 'backup' },
  'backup-copies': { title: t`Copies of backups`, icon: 'copyElsewhere' },
  battery: { title: t`Batteries`, icon: 'level' },
  'computer-disk': { title: t`Disk of a computer`, icon: 'disk' },
  'computer-gone': { title: t`Missing computers`, icon: 'computer' },
  'computer-heat': { title: t`Heat`, icon: 'heat' },
  disk: { title: t`Disk of the hub`, icon: 'hub' },
  'files-folder': { title: t`Files of the hub`, icon: 'folder' },
  'folders-apart': { title: t`Synced folders`, icon: 'syncFolders' },
  key: { title: t`Tailscale keys`, icon: 'expires' },
  'node-link': { title: t`tsynapse is off`, icon: 'disconnect' },
  'not-back': { title: t`After a restart`, icon: 'restart' },
  'phone-storage': { title: t`Storage of a phone`, icon: 'disk' },
  'place-offline': { title: t`Places offline`, icon: 'place' },
  push: { title: t`Push messages`, icon: 'push' },
  restored: { title: t`After a restore`, icon: 'backup' },
  restarts: { title: t`Stops of the hub`, icon: 'stop' },
  'silent-phone': { title: t`Stopped phone apps`, icon: 'phone' },
  tailnet: { title: t`Tailnet`, icon: 'notConnected' },
};

export function topicOf(kind: string, label: string) {
  const topic = topics[kind];
  return topic
    ? { ...topic, hint: label }
    : { title: label, icon: 'problem' as const, hint: undefined };
}
