import type { FileGroup } from '@tsynapse/api';

import type { StoredEntry } from './file-entries';

type From = { readonly projectName?: string | undefined };

export const madeBy = ({ projectName }: From, deviceName: string | undefined) =>
  projectName && deviceName ? `${projectName}, on ${deviceName}` : (projectName ?? deviceName);

export const countOf = (count: number) => (count === 1 ? '1 file' : `${count} files`);

export function groupCount({ arrived, count }: Pick<FileGroup, 'arrived' | 'count'>): string {
  return arrived < count ? `${arrived} of ${countOf(count)}` : countOf(arrived);
}

export function groupDelivery(
  { recipientId, delivered, arrived, count }: FileGroup,
  recipientName: string | undefined,
): string | undefined {
  if (!recipientId) return undefined;
  const target = `For ${recipientName ?? 'one device'}`;
  if (delivered === 0) return `${target}, waiting`;
  return delivered < arrived || arrived < count
    ? `${target}, ${delivered} delivered`
    : `${target}, delivered`;
}

export const filesIn = (entries: readonly StoredEntry[]) =>
  entries.reduce((sum, entry) => sum + ('group' in entry ? entry.group.arrived : 1), 0);

export function deletionQuestion(entries: readonly StoredEntry[]) {
  const [first] = entries;
  if (entries.length === 1 && first && 'file' in first) {
    return {
      title: 'Delete this file?',
      message: `"${first.file.name}" is deleted from the hub for every device.`,
    };
  }
  const count = countOf(filesIn(entries));
  if (entries.length === 1 && first && 'group' in first) {
    return {
      title: `Delete ${count}?`,
      message: `"${first.group.name}" is deleted from the hub for every device, with all its files.`,
    };
  }
  return { title: `Delete ${count}?`, message: 'They are deleted from the hub for every device.' };
}
