import { plural, t } from '@lingui/core/macro';
import type { FileGroup } from '@tsynapse/api';

import { forWhom } from './file-facts';
import type { StoredEntry } from './file-entries';

type From = { readonly projectName?: string | undefined };

export const madeBy = ({ projectName }: From, deviceName: string | undefined) =>
  projectName && deviceName ? t`${projectName}, on ${deviceName}` : (projectName ?? deviceName);

export const fileIsGone = {
  title: t`This file no longer exists`,
  message: t`It was deleted or it expired.`,
};

export const countOf = (count: number) => plural(count, { one: '# file', other: '# files' });

export const partOf = (part: number, count: number) =>
  plural(count, { one: `${part} of # file`, other: `${part} of # files` });

export function groupCount({ arrived, count }: Pick<FileGroup, 'arrived' | 'count'>): string {
  return arrived < count ? partOf(arrived, count) : countOf(arrived);
}

export function groupDelivery(
  { recipientId, delivered, arrived, count }: FileGroup,
  recipientName: string | undefined,
): string | undefined {
  if (!recipientId) return undefined;
  const target = forWhom(recipientName);
  if (delivered === 0) return [target, t`waiting`].join(', ');
  const isAll = delivered === arrived && arrived === count;
  const state = isAll ? t`delivered` : t`${delivered} delivered`;
  return [target, state].join(', ');
}

export const filesIn = (entries: readonly StoredEntry[]) =>
  entries.reduce((sum, entry) => sum + ('group' in entry ? entry.group.arrived : 1), 0);

export function deletionQuestion(entries: readonly StoredEntry[]) {
  const [first] = entries;
  if (entries.length === 1 && first && 'file' in first) {
    const { name } = first.file;
    return {
      title: t`Delete this file?`,
      message: t`"${name}" is deleted from the hub for every device.`,
    };
  }
  const title = plural(
    { count: filesIn(entries) },
    { one: 'Delete # file?', other: 'Delete # files?' },
  );
  if (entries.length === 1 && first && 'group' in first) {
    const { name } = first.group;
    return {
      title,
      message: t`"${name}" is deleted from the hub for every device, with all its files.`,
    };
  }
  return { title, message: t`They are deleted from the hub for every device.` };
}
