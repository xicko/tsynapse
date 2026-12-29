import { useInfiniteQuery, useQuery, type InfiniteData } from '@tanstack/react-query';

import { useHub } from '@/hub/hub-session';
import { withRows } from '@/queries/with-data';

import { explorerOfHub } from './hub-provider';
import { explorerOfPhone } from './phone-provider';
import type { Entry, Explorer, FolderPage, FolderWish } from './provider';
import { here, type Spot } from './spot';
import { codeOf } from './troubles';

const keys = {
  places: (deviceId: string) => ['explorer', deviceId, 'places'] as const,
  folder: ({ spot, ...rest }: FolderWish) =>
    ['explorer', spot.deviceId, 'folder', spot.placeId, spot.path, rest] as const,
  entry: ({ deviceId, placeId, path }: Spot) =>
    ['explorer', deviceId, 'entry', placeId, path] as const,
  thumbnail: ({ deviceId, placeId, path }: Spot, changedAt: string | undefined) =>
    ['explorer', deviceId, 'thumbnail', placeId, path, changedAt] as const,
};

function useExplorerOf(deviceId: string): Explorer {
  const { api } = useHub();
  return deviceId === here && explorerOfPhone ? explorerOfPhone : explorerOfHub(api);
}

export function usePlaces(deviceId: string) {
  const explorer = useExplorerOf(deviceId);
  return useQuery({
    queryKey: keys.places(deviceId),
    queryFn: ({ signal }) => explorer.places(deviceId, signal),
    staleTime: 0,
  });
}

type Pages = InfiniteData<FolderPage, string | undefined>;

const inOne = ({ pages }: Pages) => ({
  entries: pages.flatMap(({ items }) => items),
  total: pages[0]?.total ?? 0,
  canWrite: pages[0]?.canWrite ?? false,
});

export function useFolder(wish: FolderWish, isReady: boolean) {
  const explorer = useExplorerOf(wish.spot.deviceId);
  const query = useInfiniteQuery({
    queryKey: keys.folder(wish),
    queryFn: ({ pageParam, signal }) => explorer.list(wish, pageParam, signal),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (page: FolderPage) => page.nextCursor,
    select: inOne,
    staleTime: 0,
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
    total: data?.total,
  };
}

export function useEntry(spot: Spot) {
  const explorer = useExplorerOf(spot.deviceId);
  return useQuery({
    queryKey: keys.entry(spot),
    queryFn: ({ signal }) => explorer.look(spot, signal),
    staleTime: 0,
  });
}

export function useThumbnail(spot: Spot, { hasThumbnail, changedAt }: Entry): string | undefined {
  const { thumbnail } = useExplorerOf(spot.deviceId);
  const { data } = useQuery({
    queryKey: keys.thumbnail(spot, changedAt),
    queryFn: () => thumbnail?.(spot) ?? null,
    staleTime: Infinity,
    gcTime: 60_000,
    enabled: hasThumbnail === true && thumbnail !== undefined,
  });
  return data ?? undefined;
}
