import { t } from '@lingui/core/macro';
import {
  ApiError,
  apiUrl,
  type Api,
  type DeviceList,
  type FileGroup,
  type File as HubFile,
} from '@tsynapse/api';
import {
  queryOptions,
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
  type QueryClient,
} from '@tanstack/react-query';

import { deviceKeys } from '@/features/devices/keys';
import { useHub } from '@/hub/hub-session';
import { isMissing } from '@/hub/is-missing';
import { hubTooOld } from '@/hub/needs-update';
import { unwrap } from '@/hub/unwrap';
import { useTellMissing } from '@/queries/missing-parts';
import { pagedQueryOptions, type Page } from '@/queries/pages';

import { entryOfFile, groupIdOf, storedEntries, type StoredEntry } from './file-entries';
import { fileKeys, type FileOrder } from './keys';
import { downloadInBrowser } from './on-device/downloads';

const mostInPage = 100;

type Listed = {
  readonly search: string;
  readonly order: FileOrder;
  readonly cursor: string | undefined;
  readonly signal: AbortSignal;
};

function refusal(error: unknown, order: FileOrder): unknown {
  if (order !== 'oldest' || !(error instanceof ApiError) || error.status !== 422) return error;
  return new ApiError(
    error.status,
    { type: 'about:blank', ...error.problem, detail: hubTooOld },
    error.headers,
  );
}

async function fetchEntries(
  api: Api,
  { search, order, cursor, signal }: Listed,
): Promise<Page<StoredEntry>> {
  const query = { cursor, ...(search ? { search } : {}) };
  try {
    const page = await unwrap(
      api.GET('/file-entries', { params: { query: { ...query, order } }, signal }),
    );
    return { ...page, items: page.items.flatMap(storedEntries) };
  } catch (error) {
    if (!isMissing(error)) throw refusal(error, order);
    const page = await unwrap(api.GET('/files', { params: { query }, signal }));
    return { ...page, items: page.items.map(entryOfFile) };
  }
}

export function useFiles(search: string, order: FileOrder = 'newest') {
  const { api } = useHub();
  return useInfiniteQuery(
    pagedQueryOptions<StoredEntry>({
      queryKey: fileKeys.list(search, order),
      fetchPage: (cursor, signal) => fetchEntries(api, { search, order, cursor, signal }),
    }),
  );
}

function knownEntries(queryClient: QueryClient): readonly StoredEntry[] {
  return queryClient
    .getQueriesData<{ readonly pages: readonly Page<StoredEntry>[] }>({ queryKey: fileKeys.lists })
    .flatMap(([, list]) => list?.pages ?? [])
    .flatMap(({ items }) => items);
}

function knownFile(queryClient: QueryClient, fileId: string): HubFile | undefined {
  const listed = knownEntries(queryClient).find(({ id }) => id === fileId);
  if (listed && 'file' in listed) return listed.file;
  return queryClient
    .getQueriesData<readonly HubFile[]>({ queryKey: fileKeys.contents })
    .flatMap(([, files]) => files ?? [])
    .find(({ id }) => id === fileId);
}

export function useFileGroup(groupId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useQuery({
    queryKey: fileKeys.group(groupId),
    queryFn: ({ signal }): Promise<FileGroup> =>
      unwrap(api.GET('/file-groups/{groupId}', { params: { path: { groupId } }, signal })),
    initialData: () => {
      const listed = knownEntries(queryClient).find(({ id }) => groupIdOf(id) === groupId);
      return listed && 'group' in listed ? listed.group : undefined;
    },
    initialDataUpdatedAt: 0,
  });
}

export async function fetchGroupFiles(
  api: Api,
  groupId: string,
  signal?: AbortSignal,
): Promise<readonly HubFile[]> {
  const files: HubFile[] = [];
  let cursor: string | undefined;
  do {
    const query = { groupId, cursor, limit: mostInPage };
    const page = await unwrap(
      api.GET('/files', { params: { query }, ...(signal ? { signal } : {}) }),
    );
    files.push(...page.items);
    cursor = page.nextCursor;
  } while (cursor);
  return files;
}

export const groupFilesOptions = (api: Api, groupId: string) =>
  queryOptions({
    queryKey: fileKeys.contentsOf(groupId),
    queryFn: ({ signal }) => fetchGroupFiles(api, groupId, signal),
  });

export function useGroupFiles(groupId: string) {
  const { api } = useHub();
  return useQuery(groupFilesOptions(api, groupId));
}

export function useFile(fileId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useQuery({
    queryKey: fileKeys.detail(fileId),
    queryFn: ({ signal }): Promise<HubFile> =>
      unwrap(api.GET('/files/{fileId}', { params: { path: { fileId } }, signal })),
    initialData: () => knownFile(queryClient, fileId),
    initialDataUpdatedAt: 0,
  });
}

export function useBrowserDownload() {
  const { api, route } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (entryId: string) => {
      const groupId = groupIdOf(entryId);
      if (groupId === undefined) {
        await api.GET('/files/{fileId}', { params: { path: { fileId: entryId } } });
        downloadInBrowser?.(`${apiUrl(route.address())}/files/${entryId}/content`);
        return;
      }
      await api.GET('/file-groups/{groupId}', { params: { path: { groupId } } });
      downloadInBrowser?.(`${apiUrl(route.address())}/file-groups/${groupId}/content`);
    },
    onError: (_, entryId) => {
      const groupId = groupIdOf(entryId);
      const queryKey = groupId === undefined ? fileKeys.detail(entryId) : fileKeys.group(groupId);
      return queryClient.invalidateQueries({ queryKey });
    },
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
  const query = useQuery({
    queryKey: deviceKeys.list,
    queryFn: ({ signal }): Promise<DeviceList> => unwrap(api.GET('/devices', { signal })),
    enabled: deviceId !== undefined,
  });
  useTellMissing(query, t`devices`);
  return query.data?.items.find(({ id }) => id === deviceId)?.displayName;
}
