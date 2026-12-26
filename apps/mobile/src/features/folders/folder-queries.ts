import type {
  CreateFolderInputBody,
  Folder,
  FolderComputer,
  FolderPlace,
  UpdateFolderInputBody,
} from '@tsynapse/api';
import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { useSettled } from '@/components/use-settled';
import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { folderKeys } from './keys';

export function useFolders() {
  const { api } = useHub();
  return useQuery({
    queryKey: folderKeys.list,
    queryFn: ({ signal }) => unwrap(api.GET('/folders', { signal })),
    select: ({ items }) => items,
  });
}

export function useFolderChecks(name: string, computers: readonly FolderPlace[]) {
  const { api } = useHub();
  const question = JSON.stringify([name, computers]);
  const isSettled = useSettled(question) === question;
  return useQuery({
    queryKey: folderKeys.check(name, computers),
    queryFn: ({ signal }) =>
      unwrap(api.POST('/folder-checks', { body: { name, computers }, signal })),
    select: ({ items }) => items,
    enabled: isSettled && name !== '' && computers.length > 0,
    placeholderData: keepPreviousData,
    staleTime: 0,
    gcTime: 0,
  });
}

type Wish = {
  readonly folderId: string | undefined;
  readonly body: CreateFolderInputBody & UpdateFolderInputBody;
};

export function useSaveFolder() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationKey: folderKeys.save,
    mutationFn: ({ folderId, body }: Wish) =>
      folderId === undefined
        ? unwrap(api.POST('/folders', { body }))
        : unwrap(api.PATCH('/folders/{folderId}', { params: { path: { folderId } }, body })),
    onSettled: () => queryClient.invalidateQueries({ queryKey: folderKeys.list }),
  });
}

export function useRemoveFolder(folderId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: folderKeys.remove(folderId),
    mutationFn: () =>
      ignoreMissing(api.DELETE('/folders/{folderId}', { params: { path: { folderId } } })),
    onError: (error) => showFailure('The folder is still kept equal', error),
    onSettled: () => queryClient.invalidateQueries({ queryKey: folderKeys.list }),
  });
}

export function useAddAgain({ id, computers }: Folder, { nodeId, path }: FolderComputer) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const params = { path: { folderId: id } };
  const others = computers
    .filter((computer) => computer.nodeId !== nodeId)
    .map((computer) => ({ nodeId: computer.nodeId, path: computer.path }));
  return useSingleMutation({
    mutationKey: folderKeys.addAgain(id, nodeId),
    mutationFn: async () => {
      await api.PATCH('/folders/{folderId}', { params, body: { computers: others } });
      await api.PATCH('/folders/{folderId}', {
        params,
        body: { computers: [...others, { nodeId, path }], join: true },
      });
    },
    onError: (error) => showFailure('The computer was not added again', error),
    onSettled: () => queryClient.invalidateQueries({ queryKey: folderKeys.list }),
  });
}
