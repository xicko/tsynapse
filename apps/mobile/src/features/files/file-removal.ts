import type { Api } from '@tsynapse/api';
import { useMutation, useQueryClient } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { isMissing } from '@/hub/is-missing';
import { inParts } from '@/queries/in-parts';

import { forgetFiles, idsIn, type StoredEntry } from './file-entries';
import { groupFilesOptions } from './files-queries';
import { fileKeys } from './keys';

const mostAtOnce = 500;

async function deleteOneByOne(api: Api, fileIds: readonly string[]): Promise<void> {
  for (const fileId of fileIds) {
    await ignoreMissing(api.DELETE('/files/{fileId}', { params: { path: { fileId } } }));
  }
}

async function deleteTogether(api: Api, entries: readonly StoredEntry[]): Promise<void> {
  const { fileIds, groupIds } = idsIn(entries);
  const [first] = fileIds;
  if (first && entries.length === 1) {
    await deleteOneByOne(api, fileIds);
    return;
  }
  try {
    await api.POST('/file-deletions', {
      body: { fileIds: [...fileIds], groupIds: [...groupIds] },
    });
  } catch (error) {
    if (!isMissing(error)) throw error;
    await deleteOneByOne(api, fileIds);
  }
}

export function useDeleteFiles() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationKey: fileKeys.removal,
    mutationFn: async (entries: readonly StoredEntry[]) => {
      for (const part of inParts(entries, mostAtOnce)) await deleteTogether(api, part);
    },
    onSuccess: (_, entries) => {
      forgetFiles(
        queryClient,
        entries.map(({ id }) => id),
      );
      const { fileIds, groupIds } = idsIn(entries);
      const inside = groupIds.flatMap(
        (groupId) => queryClient.getQueryData(groupFilesOptions(api, groupId).queryKey) ?? [],
      );
      const gone = [
        ...[...fileIds, ...inside.map(({ id }) => id)].map(fileKeys.detail),
        ...groupIds.flatMap((groupId) => [fileKeys.group(groupId), fileKeys.contentsOf(groupId)]),
      ];
      for (const queryKey of gone) queryClient.removeQueries({ queryKey });
    },
    onSettled: () => {
      if (queryClient.isMutating({ mutationKey: fileKeys.removal }) > 1) return;
      for (const queryKey of [fileKeys.lists, fileKeys.groups, fileKeys.contents, fileKeys.space]) {
        void queryClient.invalidateQueries({ queryKey });
      }
    },
  });
}
