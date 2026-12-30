import {
  queryOptions,
  useInfiniteQuery,
  useQueries,
  useQuery,
  type InfiniteData,
  type QueryClient,
} from '@tanstack/react-query';
import { Platform } from 'react-native';
import { useShallow } from 'zustand/react/shallow';

import { useHub } from '@/hub/hub-session';
import { triesAgain } from '@/hub/query-client';
import { useHubAddress } from '@/hub/use-hub-address';
import { withRows } from '@/queries/with-data';

import { explorerOfHub } from './hub-provider';
import { hasEnded, lookEvery } from './job-words';
import { explorerKeys } from './keys';
import { explorerOfPhone } from './phone-provider';
import type { Entry, Explorer, FolderPage, FolderWish, Job } from './provider';
import { here, type Spot } from './spot';
import { useStartedJobsStore } from './started-jobs';
import { codeOf } from './troubles';

export async function readAgain(queryClient: QueryClient, deviceId: string): Promise<void> {
  const parts = ['folder', 'places', 'entry'];
  await Promise.all(
    parts.map((part) => queryClient.invalidateQueries({ queryKey: ['explorer', deviceId, part] })),
  );
}

export const readFoldersAgain = (queryClient: QueryClient, deviceId: string): Promise<void> =>
  queryClient.invalidateQueries({ queryKey: ['explorer', deviceId, 'folder'] });

function useExplorers() {
  const { api } = useHub();
  const hubAddress = useHubAddress();
  return (deviceId: string): Explorer =>
    deviceId === here && explorerOfPhone ? explorerOfPhone : explorerOfHub(api, hubAddress);
}

export const useExplorerOf = (deviceId: string): Explorer => useExplorers()(deviceId);

export function usePlaces(deviceId: string) {
  const explorer = useExplorerOf(deviceId);
  return useQuery({
    queryKey: explorerKeys.places(deviceId),
    queryFn: ({ signal }) => explorer.places(deviceId, signal),
    staleTime: 0,
  });
}

const looksAgainAfter = 1_000;
const longestWait = 30_000;
const isStillReading = (error: unknown) => codeOf(error) === 'reading';

const oneAnswerCounts = {
  retry: (failures: number, error: Error) =>
    isStillReading(error) || (codeOf(error) === undefined && triesAgain(failures, error)),
  retryDelay: (failures: number, error: Error) =>
    isStillReading(error) ? looksAgainAfter : Math.min(1_000 * 2 ** failures, longestWait),
  refetchOnWindowFocus: ({ state }: { readonly state: { readonly error: unknown } }) =>
    Platform.OS === 'web' && codeOf(state.error) !== 'login',
};

type Pages = InfiniteData<FolderPage, string | undefined>;

const inOne = ({ pages }: Pages) => ({
  entries: pages.flatMap(({ items }) => items),
  total: pages[0]?.total ?? 0,
  canWrite: pages[0]?.canWrite ?? false,
  mark: pages[0]?.mark,
  archive: pages[0]?.archive,
  notShown: pages[0]?.notShown,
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
  const { data, error, errorUpdateCount, dataUpdatedAt, fetchNextPage, refetch } = query;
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
        errorUpdateCount,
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

const freshFor = 10_000;

export const jobsOptions = (deviceId: string, changes: Explorer['changes']) =>
  queryOptions({
    queryKey: explorerKeys.jobs(deviceId),
    queryFn: ({ signal }) => changes?.jobs(deviceId, signal) ?? [],
  });

const watchedJobs = (deviceId: string, { changes }: Explorer) =>
  queryOptions({
    ...jobsOptions(deviceId, changes),
    staleTime: freshFor,
    refetchInterval: ({ state }) =>
      !state.error && state.data?.some((job) => !hasEnded(job)) ? lookEvery(deviceId) : false,
    enabled: changes !== undefined,
  });

export const useJobs = (deviceId: string) =>
  useQuery(watchedJobs(deviceId, useExplorerOf(deviceId)));

export type JobOfDevice = { readonly deviceId: string; readonly job: Job };

export function useArrivingJobs(toDeviceId: string): readonly JobOfDevice[] {
  const explorerOf = useExplorers();
  const senders = useStartedJobsStore(
    useShallow(({ started }) => [
      ...new Set(
        started.filter(({ job }) => job.toDeviceId === toDeviceId).map(({ deviceId }) => deviceId),
      ),
    ]),
  );
  return useQueries({
    queries: senders.map((deviceId) => watchedJobs(deviceId, explorerOf(deviceId))),
  }).flatMap(({ data, error }, index) => {
    const deviceId = senders[index];
    if (deviceId === undefined) return [];
    return (data ?? [])
      .filter((job) => job.toDeviceId === toDeviceId)
      .map((job) => ({ deviceId, job: error ? { ...job, isAway: true } : job }));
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
