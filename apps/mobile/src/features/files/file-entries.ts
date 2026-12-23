import type { FileEntry, FileGroup, File as HubFile } from '@tsynapse/api';
import type { QueryClient } from '@tanstack/react-query';

import { withoutItem } from '@/queries/pages';

import { fileKeys } from './keys';

export type StoredEntry =
  | { readonly id: string; readonly file: HubFile }
  | { readonly id: string; readonly group: FileGroup };

type EntryChoice = {
  readonly fileIds: readonly string[];
  readonly groupIds: readonly string[];
};

const groupPrefix = 'group-';

export const groupEntryId = (groupId: string) => groupPrefix + groupId;

export function groupIdOf(entryId: string): string | undefined {
  return entryId.startsWith(groupPrefix) ? entryId.slice(groupPrefix.length) : undefined;
}

export const nameOf = (entry: StoredEntry) =>
  'group' in entry ? entry.group.name : entry.file.name;

export const entryOfFile = (file: HubFile): StoredEntry => ({ id: file.id, file });

export function storedEntries({ file, group }: FileEntry): readonly StoredEntry[] {
  if (file) return [entryOfFile(file)];
  return group ? [{ id: groupEntryId(group.id), group }] : [];
}

export function idsIn(entries: readonly StoredEntry[]): EntryChoice {
  const fileIds: string[] = [];
  const groupIds: string[] = [];
  for (const entry of entries) {
    if ('group' in entry) groupIds.push(entry.group.id);
    else fileIds.push(entry.file.id);
  }
  return { fileIds, groupIds };
}

export function forgetFiles(queryClient: QueryClient, entryIds: readonly string[]): void {
  for (const entryId of entryIds) {
    queryClient.setQueriesData({ queryKey: fileKeys.lists }, withoutItem(entryId));
  }
}
