import {
  ApiError,
  apiUrl,
  type DeviceList,
  type File as HubFile,
  type PageFile,
} from '@tsynapse/api';
import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';

import { deviceKeys } from '@/features/devices/keys';
import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { pagedQueryOptions, withoutItem } from '@/queries/pages';

import { fileKeys } from './keys';
import { downloadInBrowser } from './on-device/downloads';

export function useFiles(search: string) {
  const { api } = useHub();
  return useInfiniteQuery(
    pagedQueryOptions<HubFile>({
      queryKey: fileKeys.list(search),
      fetchPage: (cursor, signal) =>
        unwrap(
          api.GET('/files', {
            params: { query: { cursor, ...(search ? { search } : {}) } },
            signal,
          }),
        ),
    }),
  );
}

export function useFile(fileId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useQuery({
    queryKey: fileKeys.detail(fileId),
    queryFn: ({ signal }): Promise<HubFile> =>
      unwrap(api.GET('/files/{fileId}', { params: { path: { fileId } }, signal })),
    initialData: () =>
      queryClient
        .getQueriesData<{ readonly pages: readonly PageFile[] }>({ queryKey: fileKeys.lists })
        .flatMap(([, list]) => list?.pages ?? [])
        .flatMap(({ items }) => items)
        .find(({ id }) => id === fileId),
    initialDataUpdatedAt: 0,
  });
}

export function useBrowserDownload() {
  const { api, hubUrl } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (fileId: string) => {
      await api.GET('/files/{fileId}', { params: { path: { fileId } } });
      downloadInBrowser?.(`${apiUrl(hubUrl)}/files/${fileId}/content`);
    },
    onError: (_, fileId) => queryClient.invalidateQueries({ queryKey: fileKeys.detail(fileId) }),
  });
}

export function useFileSpace() {
  const { api } = useHub();
  return useQuery({
    queryKey: fileKeys.space,
    queryFn: ({ signal }) => unwrap(api.GET('/file-space', { signal })),
  });
}

export function useDeviceName(deviceId: string | undefined): string | undefined {
  const { api } = useHub();
  const { data } = useQuery({
    queryKey: deviceKeys.list,
    queryFn: ({ signal }): Promise<DeviceList> => unwrap(api.GET('/devices', { signal })),
    enabled: deviceId !== undefined,
  });
  return data?.items.find(({ id }) => id === deviceId)?.displayName;
}

export function useDeleteFile() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationKey: fileKeys.removal,
    mutationFn: async (fileId: string) => {
      try {
        await api.DELETE('/files/{fileId}', { params: { path: { fileId } } });
      } catch (error) {
        if (!(error instanceof ApiError) || error.status !== 404) throw error;
      }
    },
    onSuccess: (_, fileId) => {
      queryClient.setQueriesData({ queryKey: fileKeys.lists }, withoutItem(fileId));
      queryClient.removeQueries({ queryKey: fileKeys.detail(fileId) });
    },
    onSettled: () => {
      if (queryClient.isMutating({ mutationKey: fileKeys.removal }) > 1) return;
      void queryClient.invalidateQueries({ queryKey: fileKeys.lists });
      void queryClient.invalidateQueries({ queryKey: fileKeys.space });
    },
  });
}
