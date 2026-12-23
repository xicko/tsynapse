import type { Api, CreateJobInputBody, Job, UpdateJobInputBody } from '@tsynapse/api';
import {
  useInfiniteQuery,
  useMutation,
  useMutationState,
  useQuery,
  useQueryClient,
  type QueryClient,
} from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';

import { useHub } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import type { Feed } from '@/queries/feed-pages';
import { pagedQueryOptions, withoutItem } from '@/queries/pages';
import { runMutation } from '@/queries/run-mutation';
import { useSingleMutation } from '@/queries/use-single-mutation';

import { jobKeys } from './keys';

const pageSize = 100;
const whileRunning = 2_000;

type Runnable = { readonly lastRun?: { readonly status: string } };

function isRunning({ lastRun }: Runnable): boolean {
  return lastRun?.status === 'running';
}

function refreshJobs(queryClient: QueryClient): void {
  void queryClient.invalidateQueries({ queryKey: jobKeys.all });
}

async function storeJob(queryClient: QueryClient, job: Job): Promise<void> {
  const list = { queryKey: jobKeys.list };
  const detail = { queryKey: jobKeys.detail(job.id) };
  await Promise.all([queryClient.cancelQueries(list), queryClient.cancelQueries(detail)]);
  queryClient.setQueriesData<Feed<Job>>(
    list,
    (jobs) =>
      jobs && {
        ...jobs,
        pages: jobs.pages.map((page) => ({
          ...page,
          items: page.items.map((item) => (item.id === job.id ? job : item)),
        })),
      },
  );
  queryClient.setQueryData(detail.queryKey, job);
}

export function useJobs() {
  const { api } = useHub();
  return useInfiniteQuery({
    ...pagedQueryOptions({
      queryKey: jobKeys.list,
      fetchPage: (cursor, signal) =>
        unwrap(api.GET('/jobs', { params: { query: { limit: pageSize, cursor } }, signal })),
    }),
    refetchInterval: ({ state }) =>
      state.data?.pages.some((page) => page.items.some(isRunning)) ? whileRunning : false,
  });
}

export function useJob(jobId: string) {
  const { api } = useHub();
  return useQuery({
    queryKey: jobKeys.detail(jobId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/jobs/{jobId}', { params: { path: { jobId } }, signal })),
    refetchInterval: ({ state }) => (state.data && isRunning(state.data) ? whileRunning : false),
  });
}

export function useJobRuns(jobId: string) {
  const { api } = useHub();
  return useInfiniteQuery({
    ...pagedQueryOptions({
      queryKey: jobKeys.runs(jobId),
      fetchPage: (cursor, signal) =>
        unwrap(
          api.GET('/jobs/{jobId}/runs', {
            params: { path: { jobId }, query: { cursor } },
            signal,
          }),
        ),
    }),
    refetchInterval: ({ state }) =>
      state.data?.pages[0]?.items[0]?.status === 'running' ? whileRunning : false,
  });
}

export function useCreateJob() {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateJobInputBody) => unwrap(api.POST('/jobs', { body })),
    onSettled: () => refreshJobs(queryClient),
  });
}

export function useChangeJob(jobId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: UpdateJobInputBody) =>
      unwrap(api.PATCH('/jobs/{jobId}', { params: { path: { jobId } }, body })),
    onSuccess: (job) => storeJob(queryClient, job),
    onSettled: () => refreshJobs(queryClient),
  });
}

export function useJobSwitch(job: Job) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  const mutationKey = jobKeys.enable(job.id);
  const { mutate } = useMutation({
    mutationKey,
    scope: { id: mutationKey.join(' ') },
    mutationFn: (enabled: boolean) =>
      unwrap(
        api.PATCH('/jobs/{jobId}', { params: { path: { jobId: job.id } }, body: { enabled } }),
      ),
    onSuccess: (saved) => storeJob(queryClient, saved),
    onError: (error) => showFailure(`${job.name} was not changed`, error),
    onSettled: () => refreshJobs(queryClient),
  });
  const unsaved = useMutationState({
    filters: { mutationKey, status: 'pending' },
    select: (mutation) => mutation.state.variables as boolean,
  }).at(-1);
  const enabled = unsaved ?? job.enabled;
  return { enabled, saving: unsaved !== undefined, toggle: () => mutate(!enabled) };
}

export function useDeleteJob(job: Job) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: jobKeys.remove(job.id),
    mutationFn: () =>
      ignoreMissing(api.DELETE('/jobs/{jobId}', { params: { path: { jobId: job.id } } })),
    onSuccess: async () => {
      await queryClient.cancelQueries({ queryKey: jobKeys.list });
      queryClient.setQueriesData({ queryKey: jobKeys.list }, withoutItem(job.id));
      showToast({ title: `${job.name} deleted` });
    },
    onError: (error) => showFailure(`${job.name} was not deleted`, error),
    onSettled: () => refreshJobs(queryClient),
  });
}

function runOptions(api: Api, queryClient: QueryClient, job: Job) {
  return {
    mutationKey: jobKeys.start(job.id),
    mutationFn: () =>
      unwrap(api.POST('/jobs/{jobId}/runs', { params: { path: { jobId: job.id } } })),
    onSuccess: () => {
      showToast({ title: `${job.name} started` });
    },
    onError: (error: Error) => showFailure(`${job.name} did not start`, error),
    onSettled: () => refreshJobs(queryClient),
  };
}

export function useRunJob(job: Job) {
  const { api } = useHub();
  return useSingleMutation(runOptions(api, useQueryClient(), job));
}

export function useJobRunner(): (job: Job) => void {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return (job) => runMutation(queryClient, runOptions(api, queryClient, job));
}
