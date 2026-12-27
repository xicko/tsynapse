import { t } from '@lingui/core/macro';
import type {
  CreateFolderInputBody,
  Folder,
  FolderComputer,
  FolderPlace,
  FolderState,
  UpdateFolderInputBody,
} from '@tsynapse/api';
import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useIsFocused } from 'expo-router';

import { useSettled } from '@/components/use-settled';
import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { isMissing } from '@/hub/is-missing';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';
import { useSingleMutation } from '@/queries/use-single-mutation';
import { useNow } from '@/time/use-now';

import { folderKeys } from './keys';

const lookEvery = 5_000;
const believedFor = 25_000;
const nothingKnown: readonly FolderState[] = [];

export function useFolders() {
  const { api } = useHub();
  return useQuery({
    queryKey: folderKeys.list,
    queryFn: ({ signal }) => unwrap(api.GET('/folders', { signal })),
    select: ({ items }) => items,
  });
}

export function useFolderStates(isWanted: boolean): readonly FolderState[] {
  const { api } = useHub();
  const isShown = useIsFocused();
  const now = useNow(lookEvery);
  const { data, dataUpdatedAt, error, refetch, isError, isLoading } = useQuery({
    queryKey: folderKeys.states,
    queryFn: ({ signal }) => unwrap(api.GET('/folder-states', { signal })),
    select: ({ items }) => items,
    enabled: isWanted && isShown,
    refetchInterval: ({ state }) => !isMissing(state.error) && lookEvery,
    staleTime: 0,
    gcTime: 0,
  });
  useTellMissing({ data, error, refetch, isLoading }, t`what is in sync`);
  const isOld = now - dataUpdatedAt > believedFor;
  return isError || isOld ? nothingKnown : (data ?? nothingKnown);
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
    onError: (error) => showFailure(t`The folder is still synced`, error),
    onSettled: () => queryClient.invalidateQueries({ queryKey: folderKeys.list }),
  });
}

export function useAddAgain({ id, computers }: Folder, { nodeId }: FolderComputer) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const places = computers.map((computer) => ({
    nodeId: computer.nodeId,
    path: computer.path,
    ...(computer.nodeId === nodeId ? { again: true } : {}),
  }));
  return useSingleMutation({
    mutationKey: folderKeys.addAgain(id, nodeId),
    mutationFn: () =>
      api.PATCH('/folders/{folderId}', {
        params: { path: { folderId: id } },
        body: { computers: places, join: true },
      }),
    onError: (error) => showFailure(t`Nothing was changed`, error),
    onSettled: () => queryClient.invalidateQueries({ queryKey: folderKeys.list }),
  });
}
