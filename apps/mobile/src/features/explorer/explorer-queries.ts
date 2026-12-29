import {
  useInfiniteQuery,
  useQuery,
  type InfiniteData,
  type QueryClient,
} from '@tanstack/react-query';
import { Platform } from 'react-native';

import { useHub } from '@/hub/hub-session';
import { triesAgain } from '@/hub/query-client';
import { useHubAddress } from '@/hub/use-hub-address';
import { withRows } from '@/queries/with-data';

import { explorerOfHub } from './hub-provider';
import { hasEnded } from './job-words';
import { explorerOfPhone } from './phone-provider';
import type { Entry, Explorer, FolderPage, FolderWish } from './provider';
import { here, type Spot } from './spot';
import { codeOf } from './troubles';

export const explorerKeys = {
  jobs: (deviceId: string) => ['explorer', deviceId, 'jobs'] as const,
  places: (deviceId: string) => ['explorer', deviceId, 'places'] as const,
  folder: ({ spot, ...rest }: FolderWish) =>
    ['explorer', spot.deviceId, 'folder', spot.placeId, spot.path, rest] as const,
  entry: ({ deviceId, placeId, path }: Spot) =>
    ['explorer', deviceId, 'entry', placeId, path] as const,
  serverKey: (deviceId: string, placeId: string) =>
    ['explorer', deviceId, 'server-key', placeId] as const,
  address: ({ deviceId, placeId, path }: Spot, hubAddress: string) =>
    ['explorer', deviceId, 'address', placeId, path, hubAddress] as const,
  thumbnail: ({ deviceId, placeId, path }: Spot, changedAt: string | undefined) =>
    ['explorer', deviceId, 'thumbnail', placeId, path, changedAt] as const,
};

export async function readAgain(queryClient: QueryClient, deviceId: string): Promise<void> {
  const parts = ['folder', 'places', 'entry'];
  await Promise.all(
    parts.map((part) => queryClient.invalidateQueries({ queryKey: ['explorer', deviceId, part] })),
  );
}

export function useExplorerOf(deviceId: string): Explorer {
  const { api } = useHub();
  const hubAddress = useHubAddress();
  return deviceId === here && explorerOfPhone ? explorerOfPhone : explorerOfHub(api, hubAddress);
}

export function usePlaces(deviceId: string) {
  const explorer = useExplorerOf(deviceId);
  return useQuery({
    queryKey: explorerKeys.places(deviceId),
    queryFn: ({ signal }) => explorer.places(deviceId, signal),
    staleTime: 0,
  });
}

const oneAnswerCounts = {
  retry: (failures: number, error: Error) =>
    codeOf(error) === undefined && triesAgain(failures, error),
  refetchOnWindowFocus: ({ state }: { readonly state: { readonly error: unknown } }) =>
    Platform.OS === 'web' && codeOf(state.error) !== 'login',
};

type Pages = InfiniteData<FolderPage, string | undefined>;

const inOne = ({ pages }: Pages) => ({
  entries: pages.flatMap(({ items }) => items),
  total: pages[0]?.total ?? 0,
  canWrite: pages[0]?.canWrite ?? false,
  mark: pages[0]?.mark,
});

export function useFolder(wish: FolderWish, isReady: boolean) {
  const explorer = useExplorerOf(wish.spot.deviceId);
  const query = useInfiniteQuery({
    queryKey: explorerKeys.folder(wish),
    queryFn: ({ pageParam, signal }) => explorer.list(wish, pageParam, signal),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (page: FolderPage) => page.nextCursor,
    select: inOne,
    staleTime: 0,
    ...oneAnswerCounts,
    enabled: isReady,
  });
  const { data, error, dataUpdatedAt, fetchNextPage, refetch } = query;
  const { fetchStatus, hasNextPage, isFetchingNextPage, isFetchNextPageError } = query;
  const readOn = async (options?: { readonly cancelRefetch: boolean }) => {
    const answer = await fetchNextPage(options);
    if (codeOf(answer.error) !== 'stale') return answer;
    await refetch();
    return fetchNextPage(options);
  };
  return {
    rows: withRows<Entry>(
      {
        error,
        dataUpdatedAt,
        refetch,
        fetchStatus,
        hasNextPage,
        isFetchingNextPage,
        isFetchNextPageError,
        fetchNextPage: readOn,
      },
      data?.entries,
    ),
    folder: data,
    hasMore: hasNextPage,
  };
}

const whileItRuns = 1_000;
const freshFor = 10_000;

export function useJobs(deviceId: string) {
  const { changes } = useExplorerOf(deviceId);
  return useQuery({
    queryKey: explorerKeys.jobs(deviceId),
    queryFn: ({ signal }) => changes?.jobs(deviceId, signal) ?? [],
    staleTime: freshFor,
    refetchInterval: ({ state }) =>
      !state.error && state.data?.some((job) => !hasEnded(job)) ? whileItRuns : false,
    enabled: changes !== undefined,
  });
}

export function useEntry(spot: Spot) {
  const explorer = useExplorerOf(spot.deviceId);
  return useQuery({
    queryKey: explorerKeys.entry(spot),
    queryFn: ({ signal }) => explorer.look(spot, signal),
    staleTime: 0,
    ...oneAnswerCounts,
  });
}

export function useThumbnail(spot: Spot, { hasThumbnail, changedAt }: Entry): string | undefined {
  const { thumbnail } = useExplorerOf(spot.deviceId);
  const { data } = useQuery({
    queryKey: explorerKeys.thumbnail(spot, changedAt),
    queryFn: () => thumbnail(spot, changedAt),
    staleTime: Infinity,
    gcTime: 60_000,
    enabled: hasThumbnail === true,
  });
  return data ?? undefined;
}
