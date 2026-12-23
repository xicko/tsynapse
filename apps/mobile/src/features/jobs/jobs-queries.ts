import type { Api, CreateJobInputBody, Job, UpdateJobInputBody } from '@tsynapse/api';
import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
  type QueryClient,
} from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';

import { usePendingChanges } from '@/changes/use-pending-changes';
import { waitForHub } from '@/changes/waiting-change';
import { useHub, type HubSession } from '@/hub/hub-session';
import { ignoreMissing } from '@/hub/ignore-missing';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import type { Feed } from '@/queries/feed-pages';
import { listedItems, pagedQueryOptions, withoutItem, type Pages } from '@/queries/pages';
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

function knownJob(queryClient: QueryClient, jobId: string): Job | undefined {
  const lists = queryClient.getQueriesData<Pages<Job>>({ queryKey: jobKeys.list });
  return listedItems(lists).find(({ id }) => id === jobId);
}

export function useJob(jobId: string) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useQuery({
    queryKey: jobKeys.detail(jobId),
    queryFn: ({ signal }) =>
      unwrap(api.GET('/jobs/{jobId}', { params: { path: { jobId } }, signal })),
    initialData: () => knownJob(queryClient, jobId),
    initialDataUpdatedAt: 0,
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

type JobSwitchChange = {
  readonly jobId: string;
  readonly name: string;
  readonly enabled: boolean;
};

export function jobSwitch(session: HubSession) {
  const { api, queryClient } = session;
  return waitForHub(session, {
    mutationKey: jobKeys.enable,
    mutationFn: ({ jobId, enabled }: JobSwitchChange) =>
      unwrap(api.PATCH('/jobs/{jobId}', { params: { path: { jobId } }, body: { enabled } })),
    onSuccess: (saved) => storeJob(queryClient, saved),
    onError: (error, { name }) => showFailure(`${name} was not changed`, error),
    onSettled: () => refreshJobs(queryClient),
  });
}

export function useJobSwitch(job: Job) {
  const { mutate } = useMutation({
    ...jobSwitch(useHub()),
    scope: { id: `job-switch-${job.id}` },
  });
  const unsaved = usePendingChanges<JobSwitchChange>(jobKeys.enable)
    .filter(({ values }) => values.jobId === job.id)
    .at(-1);
  const enabled = unsaved?.values.enabled ?? job.enabled;
  return {
    enabled,
    saving: unsaved !== undefined,
    toggle: () => mutate({ jobId: job.id, name: job.name, enabled: !enabled }),
  };
}

export function useDeleteJob(job: Job) {
  const { api } = useHub();
  const queryClient = useQueryClient();
  return useSingleMutation({
    mutationKey: jobKeys.remove(job.id),
    mutationFn: (_goOn: (() => void) | undefined) =>
      ignoreMissing(api.DELETE('/jobs/{jobId}', { params: { path: { jobId: job.id } } })),
    onSuccess: async (_, goOn) => {
      await queryClient.cancelQueries({ queryKey: jobKeys.list });
      queryClient.setQueriesData({ queryKey: jobKeys.list }, withoutItem(job.id));
      goOn?.();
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
